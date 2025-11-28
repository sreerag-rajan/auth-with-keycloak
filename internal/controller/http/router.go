package http

import (
	v1 "auth-service/internal/controller/http/v1"
	"auth-service/internal/service"
	"auth-service/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(authService *service.AuthService) *gin.Engine {
	r := gin.New()

	// Middleware
	r.Use(gin.Recovery())
	r.Use(middleware.RequestTrace())
	r.Use(middleware.Logger())

	// Controllers
	authController := v1.NewAuthController(authService)
	healthController := v1.NewHealthController()

	// Health check routes (no middleware for faster response)
	r.GET("/health", healthController.Health)
	r.GET("/ready", healthController.Ready)

	// Routes
	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
		}

		users := api.Group("/users")
		{
			users.GET("/:id", authController.GetUser)
		}
	}

	return r
}
