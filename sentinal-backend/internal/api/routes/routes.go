package routes

import (
	"sentinal-backend/internal/api/handlers"
	"sentinal-backend/internal/queue"
	"sentinal-backend/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func RegisterRoutes(r *gin.Engine, log zerolog.Logger, redisClient *queue.RedisClient, repo *repository.ExecutionRepository) {
	api := r.Group("/api/v1")

	{
		api.GET("/health", handlers.HealthHandler(log))
		api.POST("/execute", handlers.ExecuteHandler(log, redisClient, repo))
		api.GET("/status/:id", handlers.StatusHandler(repo))
	}
}

func RegisterDocumentRoutes(r *gin.Engine, log zerolog.Logger, redisClient *queue.RedisClient, repo *repository.DocumentRepository) {
	api := r.Group("/api/v1")

	{
		api.POST("/documents", handlers.CreateDocumentHandler(repo))
		api.GET("/documents/:id", handlers.GetDocumentHandler(repo))
		api.PUT("/documents/:id", handlers.UpdateDocumentHandler(repo))
	}
}
