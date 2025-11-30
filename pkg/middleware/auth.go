package middleware

import (
	"auth-service/internal/infrastructure/keycloak"
	"auth-service/pkg/logger"
	"encoding/base64"
	"encoding/json"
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

		// Extract user information from JWT token claims
		// Decode the JWT token to get claims (sub, preferred_username, etc.)
		userID := ""
		username := ""

		// JWT tokens have 3 parts separated by dots: header.payload.signature
		parts := strings.Split(token, ".")
		if len(parts) == 3 {
			// Decode the payload (second part)
			payload, err := base64.RawURLEncoding.DecodeString(parts[1])
			if err == nil {
				var claims map[string]interface{}
				if err := json.Unmarshal(payload, &claims); err == nil {
					// Extract sub (user ID)
					if sub, ok := claims["sub"].(string); ok {
						userID = sub
					}

					// Extract preferred_username or username
					if preferredUsername, ok := claims["preferred_username"].(string); ok {
						username = preferredUsername
					} else if usernameClaim, ok := claims["username"].(string); ok {
						username = usernameClaim
					}
				}
			}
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

