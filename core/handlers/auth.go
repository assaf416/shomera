package handlers

import (
	"net/http"
	"perla/shared/auth"
	"perla/shared/db"
	"perla/shared/models"
	"time"

	"github.com/gin-gonic/gin"
)

var jwtManager *auth.JWTManager

// InitAuthHandlers initializes JWT manager for auth handlers
func InitAuthHandlers(jwt *auth.JWTManager) {
	jwtManager = jwt
}

// Login authenticates a user and returns JWT tokens
// @Summary User login
// @Description Authenticate user with email and password, returns JWT access and refresh tokens
// @Param input body map[string]string true "Login credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid email or password format",
			"code":  "AUTH_INVALID_INPUT",
		})
		return
	}

	var user models.User
	result := db.DB.Where("email = ?", input.Email).First(&user)

	if result.Error != nil || !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
			"code":  "AUTH_INVALID_CREDENTIALS",
		})
		return
	}

	// Check if account is locked
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Account locked due to too many failed attempts",
			"code":  "AUTH_ACCOUNT_LOCKED",
		})
		return
	}

	// Verify password
	if !auth.VerifyPassword(user.PasswordHash, input.Password) {
		user.LoginAttempts++
		if user.LoginAttempts >= 5 {
			lockTime := time.Now().Add(30 * time.Minute)
			user.LockedUntil = &lockTime
		}
		db.DB.Save(&user)

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
			"code":  "AUTH_INVALID_CREDENTIALS",
		})
		return
	}

	// Reset login attempts on successful login
	user.LoginAttempts = 0
	now := time.Now()
	user.LastLoginAt = &now
	db.DB.Save(&user)

	// Determine role
	role := user.Role
	if role == "" {
		if user.Agent {
			role = "agent"
		} else if user.Client {
			role = "employer_staff"
		} else {
			role = "employee"
		}
	}

	// Generate JWT tokens
	accessToken, err := jwtManager.GenerateAccessToken(user.ID, user.Email, user.Name, role, user.EmployerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
			"code":  "AUTH_TOKEN_GENERATION_FAILED",
		})
		return
	}

	refreshToken, err := jwtManager.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate refresh token",
			"code":  "AUTH_REFRESH_TOKEN_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":          user.ID,
			"email":       user.Email,
			"name":        user.Name,
			"role":        role,
			"employer_id": user.EmployerID,
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    86400, // 24 hours in seconds
	})
}

// Logout invalidates the user session (placeholder for token blacklist future implementation)
// @Summary User logout
// @Description Logout the current user (token becomes invalid)
// @Success 200 {object} map[string]interface{}
// @Router /auth/logout [post]
func Logout(c *gin.Context) {
	// In a real application, we would add the token to a blacklist
	// For now, we just return success. Token will expire naturally.
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

// RefreshToken refreshes an expired access token using refresh token
// @Summary Refresh access token
// @Description Get a new access token using a valid refresh token
// @Param input body map[string]string true "Refresh token"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/refresh [post]
func RefreshToken(c *gin.Context) {
	var input struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing refresh token",
			"code":  "AUTH_MISSING_REFRESH_TOKEN",
		})
		return
	}

	// Validate refresh token
	claims, err := jwtManager.ValidateToken(input.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid or expired refresh token",
			"code":  "AUTH_INVALID_REFRESH_TOKEN",
		})
		return
	}

	// Get user to refresh their role and employer_id
	var user models.User
	result := db.DB.First(&user, claims.UserID)
	if result.Error != nil || !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not found or inactive",
			"code":  "AUTH_USER_NOT_FOUND",
		})
		return
	}

	role := user.Role
	if role == "" {
		if user.Agent {
			role = "agent"
		} else if user.Client {
			role = "employer_staff"
		} else {
			role = "employee"
		}
	}

	// Generate new access token
	accessToken, err := jwtManager.GenerateAccessToken(user.ID, user.Email, user.Name, role, user.EmployerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
			"code":  "AUTH_TOKEN_GENERATION_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
		"expires_in":   86400,
	})
}

// GetCurrentUser returns the current authenticated user
// @Summary Get current user
// @Description Get information about the currently authenticated user
// @Security Bearer
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/me [get]
func GetCurrentUser(c *gin.Context) {
	userID := auth.GetUserID(c)
	if userID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
			"code":  "AUTH_NOT_AUTHENTICATED",
		})
		return
	}

	var user models.User
	result := db.DB.First(&user, userID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
			"code":  "AUTH_USER_NOT_FOUND",
		})
		return
	}

	role := user.Role
	if role == "" {
		if user.Agent {
			role = "agent"
		} else if user.Client {
			role = "employer_staff"
		} else {
			role = "employee"
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":          user.ID,
			"email":       user.Email,
			"name":        user.Name,
			"phone_no":    user.PhoneNo,
			"role":        role,
			"employer_id": user.EmployerID,
			"is_active":   user.IsActive,
			"last_login":  user.LastLoginAt,
		},
	})
}

// ChangePassword allows user to change their password
// @Summary Change password
// @Description Change the current user's password
// @Security Bearer
// @Param input body map[string]string true "Old and new password"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/change-password [post]
func ChangePassword(c *gin.Context) {
	userID := auth.GetUserID(c)
	if userID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
			"code":  "AUTH_NOT_AUTHENTICATED",
		})
		return
	}

	var input struct {
		OldPassword string `json:"old_password" binding:"required,min=8"`
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid password format",
			"code":  "AUTH_INVALID_PASSWORD_FORMAT",
		})
		return
	}

	if err := auth.IsValidPassword(input.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
			"code":  "AUTH_INVALID_PASSWORD",
		})
		return
	}

	var user models.User
	result := db.DB.First(&user, userID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
			"code":  "AUTH_USER_NOT_FOUND",
		})
		return
	}

	// Verify old password
	if !auth.VerifyPassword(user.PasswordHash, input.OldPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid current password",
			"code":  "AUTH_INVALID_OLD_PASSWORD",
		})
		return
	}

	// Hash and save new password
	newHash, err := auth.HashPassword(input.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update password",
			"code":  "AUTH_PASSWORD_UPDATE_FAILED",
		})
		return
	}

	user.PasswordHash = newHash
	db.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"message": "Password changed successfully",
	})
}
