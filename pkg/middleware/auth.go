package middleware

import (
	"auth-service/internal/infrastructure/keycloak"
	"auth-service/pkg/logger"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const UserIDKey = "UserID"
const UsernameKey = "Username"
const AuthorizationHeader = "Authorization"
const BearerPrefix = "Bearer "

// AuthMiddleware validates JWT tokens from Authorization header
// and extracts user information into the context
func AuthMiddleware(kc *keycloak.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			logger.ErrorAPI("Missing authorization header", nil)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing authorization header"})
			c.Abort()
			return
		}

		// Check Bearer prefix
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			logger.ErrorAPI("Invalid authorization header format", nil)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		// Extract token
		token := strings.TrimPrefix(authHeader, BearerPrefix)
		if token == "" {
			logger.ErrorAPI("Empty token", nil)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Empty token"})
			c.Abort()
			return
		}

		// Validate token using Keycloak introspection
		rptResult, err := kc.RetrospectToken(c.Request.Context(), token)
		if err != nil {
			logger.ErrorAPI("Token validation failed", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Check if token is active
		if rptResult == nil || !*rptResult.Active {
			logger.ErrorAPI("Token is not active", nil)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is not active"})
			c.Abort()
			return
		}

		// Extract user information from token
		// The token introspection result contains user info
		userID := ""
		username := ""

		if rptResult.Sub != nil {
			userID = *rptResult.Sub
		}

		// Try to get username from token claims
		if rptResult.Username != nil {
			username = *rptResult.Username
		} else if rptResult.PreferredUsername != nil {
			username = *rptResult.PreferredUsername
		}

		// Store user info in context
		c.Set(UserIDKey, userID)
		c.Set(UsernameKey, username)

		logger.Log(logger.Debug, logger.CategoryAPI, "Token validated",
			zap.String("user_id", userID),
			zap.String("username", username),
		)

		c.Next()
	}
}

