package routes

import (
	"perla/core/handlers"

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
func SetupAuthRoutes(api *gin.RouterGroup) {
	auth := api.Group("/auth")
	{
		auth.POST("/login", handlers.Login)
		auth.POST("/logout", handlers.Logout)
		auth.GET("/me", handlers.GetCurrentUser)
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
