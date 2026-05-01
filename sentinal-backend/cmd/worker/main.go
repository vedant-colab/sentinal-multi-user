package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sentinal-backend/internal/api/config"
	executor "sentinal-backend/internal/executer"
	"sentinal-backend/internal/models"
	"sentinal-backend/internal/queue"
	"sentinal-backend/internal/repository"
	"sentinal-backend/pkg/logger"

	"github.com/rs/zerolog"
)

func main() {
	log := logger.Init()
	cfg := config.LoadConfig()

	db := repository.NewPostgres(cfg.PostgresDSN)
	repo := repository.NewExecutionRepository(db)

	redisClient := queue.NewRedisClient(cfg.RedisAddr)

	log.Info().Msg("Worker started")

	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Info().Str("signal", sig.String()).Msg("shutting down worker")
		cancel()
	}()

	workerCount := 3
	sem := make(chan struct{}, workerCount)
	for i := 0; i < workerCount; i++ {
		workerID := i
		go func() {
			workerLog := log.With().Int("worker_id", workerID).Logger()
			startWorker(ctx, workerLog, redisClient, repo, sem)
		}()
	}
	<-ctx.Done()
	log.Info().Msg("All workers stopped")
	// startWorker(log, redisClient, repo)
}
func startWorker(
	ctx context.Context,
	log zerolog.Logger,
	redisClient *queue.RedisClient,
	repo *repository.ExecutionRepository,
	sem chan struct{},
) {
	defer func() {
		if r := recover(); r != nil {
			log.Error().Msg("worker panicked")
		}
	}()
	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("worker shutting down gracefully")
			return
		default:
		}
		jobStr, err := redisClient.PopJob(ctx)
		if err != nil {
			log.Error().Err(err).Msg("failed to pop job")
			continue
		}

		var job models.Job
		err = json.Unmarshal([]byte(jobStr), &job)
		if err != nil {
			log.Error().Err(err).Msg("failed to parse job")
			continue
		}

		log.Info().
			Str("job_id", job.ID).
			Str("request_id", job.RequestID).
			Str("language", job.Language).
			Msg("job received")

		_ = redisClient.Client.Incr(ctx, "metrics:total_jobs").Err()

		// mark as running
		if err := repo.UpdateExecution(job.ID, "running", "", ""); err != nil {
			log.Error().Err(err).Msg("failed to set running state")
		}

		// get executor
		exec := executor.GetExecutor(job.Language)
		if exec == nil {
			log.Error().
				Str("job_id", job.ID).
				Msg("unsupported language")

			_ = repo.UpdateExecution(job.ID, "failed", "", "unsupported language")
			continue
		}

		// execute
		start := time.Now()
		sem <- struct{}{}
		result, execErr := exec.Execute(job)
		<-sem
		duration := time.Since(start)

		status := "success"
		errorMsg := result.Stderr
		if execErr != nil && errorMsg == "" {
			errorMsg = execErr.Error()
		}

		if execErr != nil {
			job.RetryCount++

			if job.RetryCount <= queue.MaxRetries {
				log.Warn().
					Str("job_id", job.ID).
					Int("retry", job.RetryCount).
					Msg("retrying job")

				_ = repo.UpdateExecution(job.ID, "retrying", "", "")

				_ = redisClient.PushRetryJob(ctx, job)

				continue // 🔴 EXIT HERE
			}

			// FINAL FAILURE
			if errorMsg == "" {
				errorMsg = execErr.Error()
			}

			log.Error().
				Str("job_id", job.ID).
				Msg("job permanently failed")

			_ = redisClient.PushDeadJob(ctx, job)
			_ = redisClient.Client.Incr(ctx, "metrics:failed_jobs").Err()
			_ = repo.UpdateExecution(job.ID, "failed", result.Stdout, errorMsg)

			continue // 🔴 EXIT HERE
		}

		// SUCCESS PATH ONLY
		if status == "success" {
			_ = redisClient.Client.Incr(ctx, "metrics:success_jobs").Err()
		}
		err = repo.UpdateExecution(
			job.ID,
			"success",
			result.Stdout,
			"",
		)

		if err != nil {
			log.Error().
				Err(err).
				Str("job_id", job.ID).
				Msg("failed to update execution")
			continue
		}

		log.Info().
			Str("job_id", job.ID).
			Dur("duration", duration).
			Msg("job completed")

		log.Info().
			Str("job_id", job.ID).
			Dur("duration", duration).
			Str("status", status).
			Msg("job completed")
	}
}
