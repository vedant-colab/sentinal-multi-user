package handlers

import (
	"sentinal-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

func CreateDocumentHandler(repo *repository.DocumentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Title    string `json:"title"`
			Language string `json:"language"`
			Content  string `json:"content"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "invalid request"})
			return
		}

		id, err := repo.CreateDocument(req.Title, req.Language, req.Content)
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to create"})
			return
		}

		c.JSON(200, gin.H{"document_id": id})
	}
}

func GetDocumentHandler(repo *repository.DocumentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		title, lang, content, err := repo.GetDocument(id)
		if err != nil {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}

		c.JSON(200, gin.H{
			"title":    title,
			"language": lang,
			"content":  content,
		})
	}
}

func UpdateDocumentHandler(repo *repository.DocumentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var req struct {
			Content string `json:"content"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "invalid request"})
			return
		}

		err := repo.UpdateDocument(id, req.Content)
		if err != nil {
			c.JSON(500, gin.H{"error": "update failed"})
			return
		}

		c.JSON(200, gin.H{"status": "updated"})
	}
}
