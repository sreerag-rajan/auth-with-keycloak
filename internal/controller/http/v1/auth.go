package v1

import (
	"auth-service/internal/domain"
	"auth-service/internal/service"
	"auth-service/pkg/logger"
	"auth-service/pkg/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthController struct {
	service *service.AuthService
}

func NewAuthController(service *service.AuthService) *AuthController {
	return &AuthController{service: service}
}

func (c *AuthController) Register(ctx *gin.Context) {
	var user domain.User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		logger.ErrorAPI("Invalid register payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := c.service.RegisterUser(ctx.Request.Context(), user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": id})
}

func (c *AuthController) Login(ctx *gin.Context) {
	var creds domain.LoginCredentials
	if err := ctx.ShouldBindJSON(&creds); err != nil {
		logger.ErrorAPI("Invalid login payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := c.service.Login(ctx.Request.Context(), creds)
	if err != nil {
		logger.ErrorAPI("Login failed", err, zap.String("username", creds.Username))
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	ctx.JSON(http.StatusOK, token)
}

func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req domain.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid refresh token payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := c.service.RefreshToken(ctx.Request.Context(), req.RefreshToken)
	if err != nil {
		logger.ErrorAPI("Token refresh failed", err)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	ctx.JSON(http.StatusOK, token)
}

func (c *AuthController) ChangePassword(ctx *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := ctx.Get(middleware.UserIDKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req domain.ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid change password payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.service.ChangePassword(ctx.Request.Context(), userID.(string), req)
	if err != nil {
		logger.ErrorAPI("Change password failed", err)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid current password"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}

func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	var req domain.ForgotPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid forgot password payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.service.ForgotPassword(ctx.Request.Context(), req)
	if err != nil {
		// Don't reveal if user exists or not for security
		logger.ErrorAPI("Forgot password failed", err)
		ctx.JSON(http.StatusOK, gin.H{"message": "If the user exists, a password reset email has been sent"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "If the user exists, a password reset email has been sent"})
}

func (c *AuthController) ResetPassword(ctx *gin.Context) {
	var req domain.ResetPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid reset password payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.service.ResetPassword(ctx.Request.Context(), req)
	if err != nil {
		logger.ErrorAPI("Reset password failed", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reset password"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}
