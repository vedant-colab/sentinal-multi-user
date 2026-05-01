package handlers

import (
	"net/http"

	"sentinal-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

func StatusHandler(repo *repository.ExecutionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		row := repo.DB.QueryRow(`
			SELECT id, status, output, error
			FROM executions
			WHERE id = $1
		`, id)

		var jobID, status, output, errMsg string

		err := row.Scan(&jobID, &status, &output, &errMsg)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"id":     jobID,
			"status": status,
			"output": output,
			"error":  errMsg,
		})
	}
}
