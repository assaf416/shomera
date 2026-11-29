package handlers

import (
	"net/http"
	"perla/shared/db"
	"perla/shared/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetEmployers returns all employers
// @Summary Get all employers
// @Description Get list of all employers with pagination
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Records per page" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /employers [get]
func GetEmployers(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "20")

	pageNum, _ := strconv.Atoi(page)
	limitNum, _ := strconv.Atoi(limit)
	offset := (pageNum - 1) * limitNum

	var employers []models.Employer
	var total int64

	db.DB.Model(&models.Employer{}).Count(&total)
	result := db.DB.Offset(offset).Limit(limitNum).Find(&employers)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": employers,
		"pagination": gin.H{
			"page": pageNum,
			"limit": limitNum,
			"total": total,
		},
	})
}

// GetEmployer returns a single employer by ID
// @Summary Get employer by ID
// @Description Get detailed information about a specific employer
// @Param id path int true "Employer ID"
// @Success 200 {object} models.Employer
// @Router /employers/{id} [get]
func GetEmployer(c *gin.Context) {
	id := c.Param("id")

	var employer models.Employer
	result := db.DB.Preload("Employments").Preload("Users").First(&employer, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employer not found"})
		return
	}

	c.JSON(http.StatusOK, employer)
}

// CreateEmployer creates a new employer
// @Summary Create new employer
// @Description Create a new employer record
// @Param input body models.Employer true "Employer data"
// @Success 201 {object} models.Employer
// @Router /employers [post]
func CreateEmployer(c *gin.Context) {
	var employer models.Employer

	if err := c.ShouldBindJSON(&employer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := db.DB.Create(&employer)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, employer)
}

// UpdateEmployer updates an existing employer
// @Summary Update employer
// @Description Update employer information
// @Param id path int true "Employer ID"
// @Param input body models.Employer true "Employer data"
// @Success 200 {object} models.Employer
// @Router /employers/{id} [put]
func UpdateEmployer(c *gin.Context) {
	id := c.Param("id")
	var employer models.Employer

	if err := db.DB.First(&employer, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employer not found"})
		return
	}

	if err := c.ShouldBindJSON(&employer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := db.DB.Save(&employer)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, employer)
}
