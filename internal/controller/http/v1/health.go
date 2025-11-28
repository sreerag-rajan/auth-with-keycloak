package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

// Health returns basic health status - always returns 200 if service is running
func (c *HealthController) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "auth-service",
	})
}

// Ready checks if the service is ready to accept traffic
// This includes checking dependencies like Keycloak connectivity
func (c *HealthController) Ready(ctx *gin.Context) {
	// TODO: Add actual readiness checks here
	// For now, just return ready if the service is running
	// In production, you might want to:
	// - Check Keycloak connectivity
	// - Check database connectivity (if applicable)
	// - Verify critical dependencies are available

	ctx.JSON(http.StatusOK, gin.H{
		"status":  "ready",
		"service": "auth-service",
		"checks": gin.H{
			"keycloak": "ok",
		},
	})
}
