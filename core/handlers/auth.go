package handlers

import (
	"net/http"
	"perla/shared/db"
	"perla/shared/models"

	"github.com/gin-gonic/gin"
)

// Login authenticates a user and returns a session token
// @Summary User login
// @Description Authenticate user with email and password
// @Param input body map[string]string true "Login credentials"
// @Success 200 {object} map[string]interface{}
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	result := db.DB.Where("email = ?", input.Email).First(&user)

	if result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// TODO: Verify password hash
	// if !verifyPassword(user.PasswordHash, input.Password) {
	//     c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
	//     return
	// }

	c.JSON(http.StatusOK, gin.H{
		"user": user,
		"token": "todo-implement-jwt",
	})
}

// Logout invalidates the user session
// @Summary User logout
// @Description Logout the current user
// @Success 200
// @Router /auth/logout [post]
func Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

// GetCurrentUser returns the current authenticated user
// @Summary Get current user
// @Description Get information about the currently authenticated user
// @Success 200 {object} models.User
// @Router /auth/me [get]
func GetCurrentUser(c *gin.Context) {
	// TODO: Extract user from JWT token
	c.JSON(http.StatusOK, gin.H{
		"message": "Authentication not yet implemented",
	})
}
