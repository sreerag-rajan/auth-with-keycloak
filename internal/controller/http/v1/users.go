package v1

import (
	"auth-service/internal/domain"
	"auth-service/internal/service"
	"auth-service/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UsersController struct {
	service *service.AuthService
}

func NewUsersController(service *service.AuthService) *UsersController {
	return &UsersController{service: service}
}

func (c *UsersController) GetUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	user, err := c.service.GetUser(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	ctx.JSON(http.StatusOK, user)
}

func (c *UsersController) UpdateUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	var req domain.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid update user payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.service.UpdateUser(ctx.Request.Context(), userID, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

func (c *UsersController) DeleteUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	err := c.service.DeleteUser(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

func (c *UsersController) ListUsers(ctx *gin.Context) {
	var req domain.UserListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.ErrorAPI("Invalid list users query parameters", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.service.ListUsers(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *UsersController) BulkCreateUsers(ctx *gin.Context) {
	var req domain.BulkUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid bulk create users payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := c.service.BulkCreateUsers(ctx.Request.Context(), req.Users)
	ctx.JSON(http.StatusOK, response)
}

func (c *UsersController) BulkDeleteUsers(ctx *gin.Context) {
	var req domain.BulkDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid bulk delete users payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := c.service.BulkDeleteUsers(ctx.Request.Context(), req.UserIDs)
	ctx.JSON(http.StatusOK, response)
}

func (c *UsersController) BulkUpdateUsers(ctx *gin.Context) {
	var req domain.BulkUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.ErrorAPI("Invalid bulk update users payload", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := c.service.BulkUpdateUsers(ctx.Request.Context(), req.Updates)
	ctx.JSON(http.StatusOK, response)
}

