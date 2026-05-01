package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func HealthHandler(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Info().Msg("Health check hit")

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	}
}
