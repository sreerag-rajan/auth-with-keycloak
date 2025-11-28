package main

import (
	"auth-service/internal/controller/http"
	"auth-service/internal/infrastructure/keycloak"
	"auth-service/internal/service"
	"auth-service/pkg/events"
	"auth-service/pkg/logger"
	"context"
	"os"

	"go.uber.org/zap"
)

func main() {
	// 1. Init Logger
	logger.Init()
	logger.InfoSystem("Starting Auth Service...")

	// 2. Init Events
	events.Init()

	// 3. Init Keycloak Client
	kcClient := keycloak.NewClient()
	if err := kcClient.Bootstrap(context.Background()); err != nil {
		logger.ErrorSystem("Failed to bootstrap Keycloak", err)
		// Don't exit, maybe it's already set up or transient error
	}

	// 4. Init Service
	authService := service.NewAuthService(kcClient)

	// 5. Init Router
	r := http.NewRouter(authService, kcClient)

	// 6. Run Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "9081"
	}
	logger.InfoSystem("Server listening", zap.String("port", port))
	if err := r.Run(":" + port); err != nil {
		logger.ErrorSystem("Server failed to start", err)
	}
}
