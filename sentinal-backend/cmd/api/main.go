package main

import (
	"sentinal-backend/internal/api/config"
	"sentinal-backend/internal/api/handlers"
	"sentinal-backend/internal/api/middleware"
	"sentinal-backend/internal/api/routes"
	"sentinal-backend/internal/queue"
	"sentinal-backend/internal/realtime"
	"sentinal-backend/internal/repository"
	"sentinal-backend/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	log := logger.Init()
	err := config.InitConfig()

	if err != nil {
		log.Fatal().Msg("Error loading env file")
	}

	cfg := config.LoadConfig()
	redisClient := queue.NewRedisClient(cfg.RedisAddr)

	db := repository.NewPostgres(cfg.PostgresDSN)
	repo := repository.NewExecutionRepository(db)
	documentRepo := repository.NewDocumentRepository(db)

	r := gin.New()
	hub := realtime.NewHub(documentRepo)

	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	rl := middleware.NewRateLimiter(redisClient.Client, 20, 60*time.Second)
	r.Use(rl.Middleware())

	routes.RegisterRoutes(r, log, redisClient, repo)
	routes.RegisterDocumentRoutes(r, log, redisClient, documentRepo)

	r.GET("/metrics", func(c *gin.Context) {
		ctx := c.Request.Context()
		total, _ := redisClient.Client.Get(ctx, "metrics:total_jobs").Int64()
		success, _ := redisClient.Client.Get(ctx, "metrics:success_jobs").Int64()
		failed, _ := redisClient.Client.Get(ctx, "metrics:failed_jobs").Int64()

		queueLen, err := redisClient.QueueLength(c)
		if err != nil {
			queueLen = -1
		}

		c.JSON(200, gin.H{
			"total_jobs":   total,
			"success_jobs": success,
			"failed_jobs":  failed,
			"queue_length": queueLen,
		})
	})

	r.GET("/ws/:id", handlers.WebSocketHandler(hub))

	PORT := cfg.AppPort
	log.Info().Msg("API server starting on")
	r.Run(":" + PORT)
}
