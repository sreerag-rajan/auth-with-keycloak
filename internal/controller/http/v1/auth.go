package v1

import (
	"auth-service/internal/domain"
	"auth-service/internal/service"
	"auth-service/pkg/logger"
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

func (c *AuthController) GetUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	user, err := c.service.GetUser(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	ctx.JSON(http.StatusOK, user)
}
