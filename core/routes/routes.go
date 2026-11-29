package routes

import (
	"perla/core/handlers"
	"perla/shared/auth"

	"github.com/gin-gonic/gin"
)

// SetupEmployeeRoutes sets up employee-related routes
func SetupEmployeeRoutes(api *gin.RouterGroup) {
	employees := api.Group("/employees")
	{
		employees.GET("", handlers.GetEmployees)
		employees.POST("", handlers.CreateEmployee)
		employees.GET("/:id", handlers.GetEmployee)
		employees.PUT("/:id", handlers.UpdateEmployee)
	}
}

// SetupEmployerRoutes sets up employer-related routes
func SetupEmployerRoutes(api *gin.RouterGroup) {
	employers := api.Group("/employers")
	{
		employers.GET("", handlers.GetEmployers)
		employers.POST("", handlers.CreateEmployer)
		employers.GET("/:id", handlers.GetEmployer)
		employers.PUT("/:id", handlers.UpdateEmployer)
	}
}

// SetupEmploymentRoutes sets up employment-related routes
func SetupEmploymentRoutes(api *gin.RouterGroup) {
	employments := api.Group("/employments")
	{
		employments.GET("", handlers.GetEmployments)
		employments.POST("", handlers.CreateEmployment)
		employments.GET("/:id", handlers.GetEmployment)
		employments.PUT("/:id", handlers.UpdateEmployment)
	}
}

// SetupAdminRoutes sets up admin API routes
func SetupAdminRoutes(api *gin.RouterGroup) {
	admin := api.Group("/admin")
	{
		admin.POST("/tokens", handlers.CreateAPIToken)
		admin.GET("/tokens", handlers.ListAPITokens)
		admin.DELETE("/tokens/:id", handlers.RevokeAPIToken)
		admin.GET("/stats", handlers.GetSystemStats)
	}
}

// SetupAuthRoutes sets up authentication routes
func SetupAuthRoutes(api *gin.RouterGroup, jwtManager *auth.JWTManager) {
	authGroup := api.Group("/auth")
	{
		// Public routes
		authGroup.POST("/login", handlers.Login)
		authGroup.POST("/refresh", handlers.RefreshToken)

		// Protected routes
		authGroup.POST("/logout", auth.AuthMiddleware(jwtManager), handlers.Logout)
		authGroup.GET("/me", auth.AuthMiddleware(jwtManager), handlers.GetCurrentUser)
		authGroup.POST("/change-password", auth.AuthMiddleware(jwtManager), handlers.ChangePassword)
	}

	// User management routes
	users := api.Group("/users")
	users.Use(auth.AuthMiddleware(jwtManager))
	{
		users.POST("", auth.RequireRole("admin", "agent"), handlers.CreateUser)
		users.GET("", auth.RequireRole("admin", "agent"), handlers.GetUsers)
		users.PUT("/:id", handlers.UpdateUser)
		users.DELETE("/:id", auth.RequireRole("admin"), handlers.DeleteUser)
	}
}

// SetupAdminWebRoutes sets up web UI routes for admin
func SetupAdminWebRoutes(web *gin.RouterGroup) {
	admin := web.Group("/admin")
	{
		admin.GET("/", handlers.AdminDashboard)
		admin.GET("/setup", handlers.SetupPage)
		admin.POST("/setup/init", handlers.InitializeSetup)
	}
}
