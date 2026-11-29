package handlers

import (
	"net/http"
	"perla/shared/auth"
	"perla/shared/db"
	"perla/shared/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateUser creates a new user (admin only)
// @Summary Create new user
// @Description Create a new user account (admin only)
// @Security Bearer
// @Param input body map[string]interface{} true "User data"
// @Success 201 {object} models.User
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /users [post]
func CreateUser(c *gin.Context) {
	role := auth.GetUserRole(c)
	if role != "admin" && role != "agent" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only admins can create users",
			"code":  "AUTH_FORBIDDEN",
		})
		return
	}

	var input struct {
		Name       string `json:"name" binding:"required"`
		Email      string `json:"email" binding:"required,email"`
		Password   string `json:"password" binding:"required,min=8"`
		Role       string `json:"role" binding:"required,oneof=agent employer_staff employee"`
		EmployerID *uint  `json:"employer_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Employer staff must be assigned to an employer
	if input.Role == "employer_staff" && input.EmployerID == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Employer staff must be assigned to an employer",
			"code":  "USER_MISSING_EMPLOYER",
		})
		return
	}

	// Validate password
	if err := auth.IsValidPassword(input.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
			"code":  "AUTH_INVALID_PASSWORD",
		})
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
			"code":  "USER_CREATION_FAILED",
		})
		return
	}

	// Check if email already exists
	var existingUser models.User
	if db.DB.Where("email = ?", input.Email).First(&existingUser).RowsAffected > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Email already exists",
			"code":  "USER_EMAIL_EXISTS",
		})
		return
	}

	user := models.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: passwordHash,
		Role:         input.Role,
		EmployerID:   input.EmployerID,
		IsActive:     true,
	}

	result := db.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
			"code":  "USER_CREATION_FAILED",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user": gin.H{
			"id":          user.ID,
			"name":        user.Name,
			"email":       user.Email,
			"role":        user.Role,
			"employer_id": user.EmployerID,
			"is_active":   user.IsActive,
		},
	})
}

// GetUsers returns all users (admin only)
// @Summary Get all users
// @Description List all users with pagination (admin only)
// @Security Bearer
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Records per page" default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /users [get]
func GetUsers(c *gin.Context) {
	role := auth.GetUserRole(c)
	if role != "admin" && role != "agent" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only admins can view users",
			"code":  "AUTH_FORBIDDEN",
		})
		return
	}

	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "20")

	pageNum, _ := strconv.Atoi(page)
	limitNum, _ := strconv.Atoi(limit)
	offset := (pageNum - 1) * limitNum

	var users []models.User
	var total int64

	db.DB.Model(&models.User{}).Count(&total)
	result := db.DB.Offset(offset).Limit(limitNum).Find(&users)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": users,
		"pagination": gin.H{
			"page":  pageNum,
			"limit": limitNum,
			"total": total,
		},
	})
}

// UpdateUser updates a user (admin only or self)
// @Summary Update user
// @Description Update user information
// @Security Bearer
// @Param id path int true "User ID"
// @Param input body map[string]interface{} true "User data"
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /users/{id} [put]
func UpdateUser(c *gin.Context) {
	userID := auth.GetUserID(c)
	role := auth.GetUserRole(c)

	id := c.Param("id")
	targetID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Check permissions: only admin or self can update
	if role != "admin" && *userID != uint(targetID) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Cannot update other users",
			"code":  "AUTH_FORBIDDEN",
		})
		return
	}

	var user models.User
	if err := db.DB.First(&user, targetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var input struct {
		Name       string `json:"name"`
		Role       string `json:"role"`
		IsActive   *bool  `json:"is_active"`
		EmployerID *uint  `json:"employer_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only admin can change role or active status
	if input.Role != "" && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only admins can change user role",
			"code":  "AUTH_FORBIDDEN",
		})
		return
	}

	// Update fields
	if input.Name != "" {
		user.Name = input.Name
	}
	if input.Role != "" {
		user.Role = input.Role
	}
	if input.IsActive != nil {
		user.IsActive = *input.IsActive
	}
	if input.EmployerID != nil {
		user.EmployerID = input.EmployerID
	}

	db.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"user": gin.H{
			"id":          user.ID,
			"name":        user.Name,
			"email":       user.Email,
			"role":        user.Role,
			"employer_id": user.EmployerID,
			"is_active":   user.IsActive,
		},
	})
}

// DeleteUser deletes a user (admin only)
// @Summary Delete user
// @Description Delete a user account (admin only)
// @Security Bearer
// @Param id path int true "User ID"
// @Success 204
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /users/{id} [delete]
func DeleteUser(c *gin.Context) {
	role := auth.GetUserRole(c)
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only admins can delete users",
			"code":  "AUTH_FORBIDDEN",
		})
		return
	}

	id := c.Param("id")
	result := db.DB.Delete(&models.User{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
