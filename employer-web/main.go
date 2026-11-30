package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"perla/shared/db"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	// Initialize database (read-only for this app)
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Setup Gin
	r := gin.Default()
	r.LoadHTMLGlob("templates/*.html")

	// Middleware
	r.Use(corsMiddleware())

	// Pages
	r.GET("/", homeHandler)
	r.GET("/employees", employeesListHandler)
	r.GET("/employees/:id", employeeDetailHandler)
	r.GET("/reports", reportsHandler)
	r.GET("/policies", policiesHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

	log.Printf("🚀 Employer Web App starting on :%s", port)
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Handlers
func homeHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"title": "דשבורד מעסיק",
		"page":  "home",
	})
}

func employeesListHandler(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"title": "עובדים",
		"page":  "employees_list",
		"pageNum": page,
	})
}

func employeeDetailHandler(c *gin.Context) {
	id := c.Param("id")
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"title":      "פרטי עובד",
		"page":       "employee_detail",
		"employeeID": id,
	})
}

func reportsHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"title": "דוחות",
		"page":  "reports",
	})
}

func policiesHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"title": "פוליסות",
		"page":  "policies",
	})
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
