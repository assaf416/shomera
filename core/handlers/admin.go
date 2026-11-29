package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"perla/shared/db"
	"perla/shared/models"

	"github.com/gin-gonic/gin"
)

// CreateAPIToken creates a new API token for external integration
// @Summary Create API token
// @Description Generate a new API token for employer integration
// @Param input body map[string]string true "Token request data"
// @Success 201 {object} models.APIToken
// @Router /admin/tokens [post]
func CreateAPIToken(c *gin.Context) {
	var input struct {
		Name    string `json:"name" binding:"required"`
		Email   string `json:"email" binding:"required,email"`
		Company string `json:"company" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
	token := hex.EncodeToString(tokenBytes)

	apiToken := models.APIToken{
		Name:    input.Name,
		Email:   input.Email,
		Company: input.Company,
		Token:   token,
	}

	result := db.DB.Create(&apiToken)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, apiToken)
}

// ListAPITokens returns all API tokens
// @Summary List API tokens
// @Description Get all active API tokens
// @Success 200 {array} models.APIToken
// @Router /admin/tokens [get]
func ListAPITokens(c *gin.Context) {
	var tokens []models.APIToken
	result := db.DB.Find(&tokens)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, tokens)
}

// RevokeAPIToken revokes an API token
// @Summary Revoke API token
// @Description Deactivate an API token
// @Param id path int true "Token ID"
// @Success 204
// @Router /admin/tokens/{id} [delete]
func RevokeAPIToken(c *gin.Context) {
	id := c.Param("id")

	result := db.DB.Delete(&models.APIToken{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetSystemStats returns system statistics
// @Summary Get system statistics
// @Description Get overview statistics about the system
// @Success 200 {object} map[string]interface{}
// @Router /admin/stats [get]
func GetSystemStats(c *gin.Context) {
	var employeeCount int64
	var employerCount int64
	var employmentCount int64
	var userCount int64

	db.DB.Model(&models.Employee{}).Count(&employeeCount)
	db.DB.Model(&models.Employer{}).Count(&employerCount)
	db.DB.Model(&models.Employment{}).Count(&employmentCount)
	db.DB.Model(&models.User{}).Count(&userCount)

	c.JSON(http.StatusOK, gin.H{
		"employees": employeeCount,
		"employers": employerCount,
		"employments": employmentCount,
		"users": userCount,
	})
}

// AdminDashboard serves the admin dashboard HTML
func AdminDashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "admin_dashboard.html", gin.H{
		"title": "Perla Admin Dashboard",
	})
}

// SetupPage serves the setup page
func SetupPage(c *gin.Context) {
	c.HTML(http.StatusOK, "setup.html", gin.H{
		"title": "Perla Setup",
	})
}

// InitializeSetup initializes the system with seed data and admin user
func InitializeSetup(c *gin.Context) {
	var input struct {
		AdminName     string `json:"admin_name" binding:"required"`
		AdminEmail    string `json:"admin_email" binding:"required,email"`
		AdminPassword string `json:"admin_password" binding:"required,min=8"`
		SeedDataPath  string `json:"seed_data_path"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create admin user
	adminUser := models.User{
		Name:   input.AdminName,
		Email:  input.AdminEmail,
		Agent:  true,
		Client: false,
	}

	// TODO: Hash password before saving
	// adminUser.PasswordHash = hashPassword(input.AdminPassword)

	result := db.DB.Create(&adminUser)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Setup completed successfully",
		"admin_id": adminUser.ID,
	})
}
