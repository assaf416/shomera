package handlers

import (
	"net/http"
	"perla/shared/db"
	"perla/shared/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetEmployments returns all employments
// @Summary Get all employments
// @Description Get list of all employment records with pagination
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Records per page" default(20)
// @Param employee_id query int false "Filter by employee ID"
// @Param employer_id query int false "Filter by employer ID"
// @Success 200 {object} map[string]interface{}
// @Router /employments [get]
func GetEmployments(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "20")
	employeeID := c.Query("employee_id")
	employerID := c.Query("employer_id")

	pageNum, _ := strconv.Atoi(page)
	limitNum, _ := strconv.Atoi(limit)
	offset := (pageNum - 1) * limitNum

	var employments []models.Employment
	var total int64

	query := db.DB

	if employeeID != "" {
		query = query.Where("employee_id = ?", employeeID)
	}
	if employerID != "" {
		query = query.Where("employer_id = ?", employerID)
	}

	query.Model(&models.Employment{}).Count(&total)
	result := query.Offset(offset).Limit(limitNum).Preload("Employee").Preload("Employer").Find(&employments)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": employments,
		"pagination": gin.H{
			"page": pageNum,
			"limit": limitNum,
			"total": total,
		},
	})
}

// GetEmployment returns a single employment by ID
// @Summary Get employment by ID
// @Description Get detailed information about a specific employment
// @Param id path int true "Employment ID"
// @Success 200 {object} models.Employment
// @Router /employments/{id} [get]
func GetEmployment(c *gin.Context) {
	id := c.Param("id")

	var employment models.Employment
	result := db.DB.Preload("Employee").Preload("Employer").First(&employment, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employment not found"})
		return
	}

	c.JSON(http.StatusOK, employment)
}

// CreateEmployment creates a new employment record
// @Summary Create new employment
// @Description Link an employee to an employer
// @Param input body models.Employment true "Employment data"
// @Success 201 {object} models.Employment
// @Router /employments [post]
func CreateEmployment(c *gin.Context) {
	var employment models.Employment

	if err := c.ShouldBindJSON(&employment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := db.DB.Create(&employment)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, employment)
}

// UpdateEmployment updates an existing employment
// @Summary Update employment
// @Description Update employment information
// @Param id path int true "Employment ID"
// @Param input body models.Employment true "Employment data"
// @Success 200 {object} models.Employment
// @Router /employments/{id} [put]
func UpdateEmployment(c *gin.Context) {
	id := c.Param("id")
	var employment models.Employment

	if err := db.DB.First(&employment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employment not found"})
		return
	}

	if err := c.ShouldBindJSON(&employment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := db.DB.Save(&employment)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, employment)
}
