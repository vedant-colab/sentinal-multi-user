package handlers

import (
	"context"
	"net/http"
	"sentinal-backend/internal/models"
	"sentinal-backend/internal/queue"

	"sentinal-backend/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type ExecuteRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

var allowedLanguages = map[string]bool{
	"go":         true,
	"python":     true,
	"javascript": true,
}

func validateRequest(req ExecuteRequest) error {
	if !allowedLanguages[req.Language] {
		return gin.Error{
			Err:  http.ErrNotSupported,
			Type: gin.ErrorTypeBind,
		}
	}

	if len(req.Code) == 0 || len(req.Code) > 50000 {
		return gin.Error{
			Err:  http.ErrContentLength,
			Type: gin.ErrorTypeBind,
		}
	}

	return nil
}

func ExecuteHandler(log zerolog.Logger, redisClient *queue.RedisClient, repo *repository.ExecutionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ExecuteRequest
		maxQueueSize := int64(100)
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		if err := validateRequest(req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}

		jobID := uuid.New().String()
		reqID := c.GetString("request_id")

		job := models.Job{
			ID:        jobID,
			Language:  req.Language,
			Code:      req.Code,
			Status:    "pending",
			RequestID: reqID,
		}
		err := repo.CreateExecution(jobID, req.Language, req.Code)
		if err != nil {
			log.Error().Err(err).Msg("failed to save job")
			c.JSON(500, gin.H{"error": "db error"})
			return
		}
		length, err := redisClient.QueueLength(c)
		if err != nil {
			log.Error().Err(err).Msg("failed to get queue length")
			c.JSON(500, gin.H{"error": "internal error"})
			return
		}

		if length >= maxQueueSize {
			c.JSON(429, gin.H{
				"error": "server busy, try later",
			})
			return
		}
		err = redisClient.PushJob(context.Background(), job)
		if err != nil {
			log.Error().Err(err).Msg("failed to push job")

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to queue job",
			})
			return
		}
		log.Info().Str("request_id", reqID).Str("job_id", jobID).Msg("job queued")

		c.JSON(http.StatusOK, gin.H{
			"job_id": jobID,
			"status": "queued",
		})
	}
}
