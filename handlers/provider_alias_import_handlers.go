package handlers

import (
	"errors"
	"gallery_api/database"
	"gallery_api/models"
	"gallery_api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PreviewIndexxxProviderAliases parses copied Indexxx site/model rows for
// review. It does not make requests to Indexxx or save aliases.
func PreviewIndexxxProviderAliases(c *gin.Context) {
	var person models.Person
	if err := database.DB.First(&person, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Person not found"})
		return
	}

	var req struct {
		Text string `json:"text" binding:"required"`
		Live bool   `json:"live"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024+256)
	if err := c.ShouldBindJSON(&req); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "pasted Indexxx rows exceed the 64 KB limit"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "pasted Indexxx rows are required"})
		return
	}
	if len(req.Text) > 64*1024 {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "pasted Indexxx rows exceed the 64 KB limit"})
		return
	}

	var candidates []services.IndexxxAliasCandidate
	var err error
	if req.Live {
		candidates, err = services.DiscoverIndexxxAliases(req.Text)
	} else {
		candidates, err = services.ParseIndexxxAliasRows(req.Text)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": candidates})
}
