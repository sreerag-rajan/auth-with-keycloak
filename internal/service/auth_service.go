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

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenResponse, error) {
	return s.kc.RefreshToken(ctx, refreshToken)
}

func (s *AuthService) UpdateUser(ctx context.Context, userID string, req domain.UpdateUserRequest) error {
	err := s.kc.UpdateUser(ctx, userID, req)
	if err != nil {
		logger.ErrorAPI("Failed to update user", err, zap.String("userID", userID))
		events.Emit("auth.user.update.failed", map[string]interface{}{
			"userID": userID,
			"error":  err.Error(),
		})
		return err
	}

	events.Emit("auth.user.update.success", map[string]interface{}{
		"userID": userID,
	})
	return nil
}

func (s *AuthService) DeleteUser(ctx context.Context, userID string) error {
	err := s.kc.DeleteUser(ctx, userID)
	if err != nil {
		logger.ErrorAPI("Failed to delete user", err, zap.String("userID", userID))
		events.Emit("auth.user.delete.failed", map[string]interface{}{
			"userID": userID,
			"error":  err.Error(),
		})
		return err
	}

	events.Emit("auth.user.delete.success", map[string]interface{}{
		"userID": userID,
	})
	return nil
}

func (s *AuthService) ListUsers(ctx context.Context, req domain.UserListRequest) (*domain.UserListResponse, error) {
	return s.kc.ListUsers(ctx, req)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID string, req domain.ChangePasswordRequest) error {
	err := s.kc.ChangePassword(ctx, userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		logger.ErrorAPI("Failed to change password", err, zap.String("userID", userID))
		return err
	}

	events.Emit("auth.user.password.change.success", map[string]interface{}{
		"userID": userID,
	})
	return nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, req domain.ForgotPasswordRequest) error {
	err := s.kc.SendPasswordResetEmail(ctx, req.Username)
	if err != nil {
		logger.ErrorAPI("Failed to send password reset email", err, zap.String("username", req.Username))
		return err
	}

	events.Emit("auth.user.password.forgot.success", map[string]interface{}{
		"username": req.Username,
	})
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, req domain.ResetPasswordRequest) error {
	// Note: In production, validate the token from the email
	// For now, we use username to identify the user
	err := s.kc.ResetPassword(ctx, req.Username, req.NewPassword)
	if err != nil {
		logger.ErrorAPI("Failed to reset password", err, zap.String("username", req.Username))
		return err
	}

	events.Emit("auth.user.password.reset.success", map[string]interface{}{
		"username": req.Username,
	})
	return nil
}

func (s *AuthService) BulkCreateUsers(ctx context.Context, users []domain.User) *domain.BulkUserResponse {
	results := s.kc.BulkCreateUsers(ctx, users)

	successCount := 0
	failedCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
			events.Emit("auth.user.create.success", map[string]interface{}{
				"userID": result.UserID,
			})
		} else {
			failedCount++
			events.Emit("auth.user.create.failed", map[string]interface{}{
				"userID": result.UserID,
				"error":  result.ErrorMessage,
			})
		}
	}

	return &domain.BulkUserResponse{
		Results: results,
		Total:   len(results),
		Success: successCount,
		Failed:  failedCount,
	}
}

func (s *AuthService) BulkDeleteUsers(ctx context.Context, userIDs []string) *domain.BulkUserResponse {
	results := s.kc.BulkDeleteUsers(ctx, userIDs)

	successCount := 0
	failedCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
			events.Emit("auth.user.delete.success", map[string]interface{}{
				"userID": result.UserID,
			})
		} else {
			failedCount++
			events.Emit("auth.user.delete.failed", map[string]interface{}{
				"userID": result.UserID,
				"error":  result.ErrorMessage,
			})
		}
	}

	return &domain.BulkUserResponse{
		Results: results,
		Total:   len(results),
		Success: successCount,
		Failed:  failedCount,
	}
}

func (s *AuthService) BulkUpdateUsers(ctx context.Context, updates []domain.BulkUpdateItem) *domain.BulkUserResponse {
	results := s.kc.BulkUpdateUsers(ctx, updates)

	successCount := 0
	failedCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
			events.Emit("auth.user.update.success", map[string]interface{}{
				"userID": result.UserID,
			})
		} else {
			failedCount++
			events.Emit("auth.user.update.failed", map[string]interface{}{
				"userID": result.UserID,
				"error":  result.ErrorMessage,
			})
		}
	}

	return &domain.BulkUserResponse{
		Results: results,
		Total:   len(results),
		Success: successCount,
		Failed:  failedCount,
	}
}
