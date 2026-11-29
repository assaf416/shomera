package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthCheck returns server health status
// @Summary Health check
// @Description Returns API health status
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "perla-core-api",
		"version": "2.0.0",
	})
}

// SetDB sets the database instance for handlers
var DB *gorm.DB

func SetDatabase(db *gorm.DB) {
	DB = db
}
