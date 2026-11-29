package main

import (
	"fmt"
	"log"
	"os"
	"perla/core/handlers"
	"perla/core/routes"
	"perla/shared/auth"
	"perla/shared/db"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	godotenv.Load()

	// Initialize database
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("✓ Database migrations completed")

	// Seed database if needed
	seedPath := os.Getenv("SEED_DATA_PATH")
	if seedPath != "" {
		if err := db.SeedFromJSON(seedPath); err != nil {
			log.Printf("Warning: Failed to seed database: %v", err)
		}
	}

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager()
	handlers.InitAuthHandlers(jwtManager)

	// Setup Gin router
	r := gin.Default()

	// Load templates
	r.LoadHTMLGlob("templates/*.html")

	// Middleware
	r.Use(corsMiddleware())
	r.Use(loggingMiddleware())

	// Health check
	r.GET("/health", handlers.HealthCheck)

	// API v1 routes
	api := r.Group("/api/v1")
	{
		routes.SetupAuthRoutes(api, jwtManager)
		routes.SetupEmployeeRoutes(api)
		routes.SetupEmployerRoutes(api)
		routes.SetupEmploymentRoutes(api)
		routes.SetupAdminRoutes(api)
	}

	// Web UI routes
	web := r.Group("")
	{
		routes.SetupAdminWebRoutes(web)
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("🚀 Core API server starting on %s", addr)
	log.Printf("📚 API Docs available at http://localhost:%s/swagger/index.html", port)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Request.Method != "OPTIONS" {
			log.Printf("[%s] %s %s - Status: %d", c.Request.Method, c.Request.URL.Path, c.ClientIP(), c.Writer.Status())
		}
	}
}
