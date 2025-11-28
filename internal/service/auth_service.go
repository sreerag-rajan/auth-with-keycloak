package service

import (
	"auth-service/internal/domain"
	"auth-service/internal/infrastructure/keycloak"
	"auth-service/pkg/events"
	"auth-service/pkg/logger"
	"context"

	"go.uber.org/zap"
)

type AuthService struct {
	kc *keycloak.Client
}

func NewAuthService(kc *keycloak.Client) *AuthService {
	return &AuthService{
		kc: kc,
	}
}

func (s *AuthService) Login(ctx context.Context, creds domain.LoginCredentials) (*domain.TokenResponse, error) {
	return s.kc.Login(ctx, creds)
}

func (s *AuthService) RegisterUser(ctx context.Context, user domain.User) (string, error) {
	// 1. Create User
	userID, err := s.kc.CreateUser(ctx, user)
	if err != nil {
		logger.ErrorAPI("Failed to create user", err, zap.String("username", user.Username))
		events.Emit("auth.user.create.failed", map[string]interface{}{
			"username": user.Username,
			"error":    err.Error(),
		})
		return "", err
	}

	// 2. Handle Tenant
	tenantID := user.TenantID
	if tenantID == "" {
		tenantID = "general"
	}

	groupID, err := s.kc.GetOrCreateGroup(ctx, tenantID)
	if err != nil {
		logger.ErrorAPI("Failed to get/create tenant group", err, zap.String("tenantID", tenantID))
		// Should we rollback user creation? For now, just log.
	} else {
		err = s.kc.AddUserToGroup(ctx, userID, groupID)
		if err != nil {
			logger.ErrorAPI("Failed to add user to tenant group", err, zap.String("userID", userID), zap.String("groupID", groupID))
		}
	}

	// 3. Emit Success Event
	events.Emit("auth.user.create.success", map[string]interface{}{
		"userID":   userID,
		"username": user.Username,
		"tenantID": tenantID,
	})

	return userID, nil
}

func (s *AuthService) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	return s.kc.GetUser(ctx, userID)
}
