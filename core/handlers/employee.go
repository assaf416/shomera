package handlers

import (
	"net/http"
	"perla/shared/db"
	"perla/shared/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetEmployees returns all employees
// @Summary Get all employees
// @Description Get list of all employees with pagination
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Records per page" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /employees [get]
func GetEmployees(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "20")

	pageNum, _ := strconv.Atoi(page)
	limitNum, _ := strconv.Atoi(limit)
	offset := (pageNum - 1) * limitNum

	var employees []models.Employee
	var total int64

	db.DB.Model(&models.Employee{}).Count(&total)
	result := db.DB.Offset(offset).Limit(limitNum).Find(&employees)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": employees,
		"pagination": gin.H{
			"page": pageNum,
			"limit": limitNum,
			"total": total,
		},
	})
}

// GetEmployee returns a single employee by ID
// @Summary Get employee by ID
// @Description Get detailed information about a specific employee
// @Param id path int true "Employee ID"
// @Success 200 {object} models.Employee
// @Router /employees/{id} [get]
func GetEmployee(c *gin.Context) {
	id := c.Param("id")

	var employee models.Employee
	result := db.DB.Preload("Employments").First(&employee, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	c.JSON(http.StatusOK, employee)
}

// CreateEmployee creates a new employee
// @Summary Create new employee
// @Description Create a new employee record
// @Param input body models.Employee true "Employee data"
// @Success 201 {object} models.Employee
// @Router /employees [post]
func CreateEmployee(c *gin.Context) {
	var employee models.Employee

	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := db.DB.Create(&employee)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, employee)
}

// UpdateEmployee updates an existing employee
// @Summary Update employee
// @Description Update employee information
// @Param id path int true "Employee ID"
// @Param input body models.Employee true "Employee data"
// @Success 200 {object} models.Employee
// @Router /employees/{id} [put]
func UpdateEmployee(c *gin.Context) {
	id := c.Param("id")
	var employee models.Employee

	if err := db.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := db.DB.Save(&employee)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, employee)
}
