package http

import (
	v1 "auth-service/internal/controller/http/v1"
	"auth-service/internal/infrastructure/keycloak"
	"auth-service/internal/service"
	"auth-service/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(authService *service.AuthService, kcClient *keycloak.Client) *gin.Engine {
	r := gin.New()

	// Middleware
	r.Use(gin.Recovery())
	r.Use(middleware.RequestTrace())
	r.Use(middleware.Logger())

	// Controllers
	authController := v1.NewAuthController(authService)
	usersController := v1.NewUsersController(authService)
	healthController := v1.NewHealthController()

	// Health check routes (no auth middleware for faster response)
	r.GET("/health", healthController.Health)
	r.GET("/ready", healthController.Ready)

	// Routes
	api := r.Group("/api/v1")
	{
		// Public auth routes (no auth middleware)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.POST("/refresh", authController.RefreshToken)
			auth.POST("/forgot-password", authController.ForgotPassword)
			auth.POST("/reset-password", authController.ResetPassword)
		}

		// Protected routes (require authentication)
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(kcClient))
		{
			// Protected auth routes
			protectedAuth := protected.Group("/auth")
			{
				protectedAuth.PUT("/change-password", authController.ChangePassword)
			}

			// User management routes
			users := protected.Group("/users")
			{
				users.GET("", usersController.ListUsers)
				users.GET("/:id", usersController.GetUser)
				users.PUT("/:id", usersController.UpdateUser)
				users.DELETE("/:id", usersController.DeleteUser)
				users.POST("/bulk", usersController.BulkCreateUsers)
				users.PUT("/bulk", usersController.BulkUpdateUsers)
				users.DELETE("/bulk", usersController.BulkDeleteUsers)
			}
		}
	}

	return r
}
