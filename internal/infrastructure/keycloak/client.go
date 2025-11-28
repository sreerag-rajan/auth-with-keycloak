package keycloak

import (
	"auth-service/internal/domain"
	"auth-service/pkg/logger"
	"context"
	"os"

	"github.com/Nerzal/gocloak/v13"
	"go.uber.org/zap"
)

type Client struct {
	gocloak      *gocloak.GoCloak
	clientID     string
	clientSecret string
	realm        string
	adminToken   *gocloak.JWT
}

func NewClient() *Client {
	url := os.Getenv("KEYCLOAK_URL")
	if url == "" {
		url = "http://localhost:9080"
	}
	realm := os.Getenv("KEYCLOAK_REALM")
	if realm == "" {
		realm = "my-app-realm"
	}
	clientID := os.Getenv("KEYCLOAK_CLIENT_ID")
	if clientID == "" {
		clientID = "auth-service"
	}
	clientSecret := os.Getenv("KEYCLOAK_CLIENT_SECRET")
	if clientSecret == "" {
		clientSecret = "my-secret-key"
	}

	client := gocloak.NewClient(url)
	return &Client{
		gocloak:      client,
		clientID:     clientID,
		clientSecret: clientSecret,
		realm:        realm,
	}
}

func (c *Client) ensureAdminToken(ctx context.Context) error {
	// Simple check, in production check expiration
	if c.adminToken == nil {
		token, err := c.gocloak.LoginClient(ctx, c.clientID, c.clientSecret, c.realm)
		if err != nil {
			return err
		}
		c.adminToken = token
	}
	return nil
}

func (c *Client) Login(ctx context.Context, creds domain.LoginCredentials) (*domain.TokenResponse, error) {
	token, err := c.gocloak.Login(ctx, c.clientID, c.clientSecret, c.realm, creds.Username, creds.Password)
	if err != nil {
		return nil, err
	}
	return &domain.TokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
	}, nil
}

func (c *Client) CreateUser(ctx context.Context, user domain.User) (string, error) {
	if err := c.ensureAdminToken(ctx); err != nil {
		return "", err
	}

	enabled := true
	kUser := gocloak.User{
		Username:      gocloak.StringP(user.Username),
		Email:         gocloak.StringP(user.Email),
		FirstName:     gocloak.StringP(user.FirstName),
		LastName:      gocloak.StringP(user.LastName),
		Enabled:       &enabled,
		EmailVerified: &enabled,
	}

	userID, err := c.gocloak.CreateUser(ctx, c.adminToken.AccessToken, c.realm, kUser)
	if err != nil {
		return "", err
	}

	// Set Password
	if user.Password != "" {
		err = c.gocloak.SetPassword(ctx, c.adminToken.AccessToken, userID, c.realm, user.Password, false)
		if err != nil {
			// Try to cleanup?
			logger.ErrorSystem("Failed to set password for user", err, zap.String("userID", userID))
			return userID, err
		}
	}

	return userID, nil
}

func (c *Client) GetOrCreateGroup(ctx context.Context, groupName string) (string, error) {
	if err := c.ensureAdminToken(ctx); err != nil {
		return "", err
	}

	// Search for group
	groups, err := c.gocloak.GetGroups(ctx, c.adminToken.AccessToken, c.realm, gocloak.GetGroupsParams{
		Search: gocloak.StringP(groupName),
	})
	if err != nil {
		return "", err
	}

	for _, g := range groups {
		if *g.Name == groupName {
			return *g.ID, nil
		}
	}

	// Create group
	id, err := c.gocloak.CreateGroup(ctx, c.adminToken.AccessToken, c.realm, gocloak.Group{
		Name: gocloak.StringP(groupName),
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

func (c *Client) AddUserToGroup(ctx context.Context, userID, groupID string) error {
	if err := c.ensureAdminToken(ctx); err != nil {
		return err
	}
	return c.gocloak.AddUserToGroup(ctx, c.adminToken.AccessToken, c.realm, userID, groupID)
}

func (c *Client) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	if err := c.ensureAdminToken(ctx); err != nil {
		return nil, err
	}
	u, err := c.gocloak.GetUserByID(ctx, c.adminToken.AccessToken, c.realm, userID)
	if err != nil {
		return nil, err
	}

	return &domain.User{
		ID:        *u.ID,
		Username:  *u.Username,
		Email:     *u.Email,
		FirstName: *u.FirstName,
		LastName:  *u.LastName,
	}, nil
}

// RetrospectToken validates a token using Keycloak's token introspection API
func (c *Client) RetrospectToken(ctx context.Context, token string) (*gocloak.IntroSpectTokenResult, error) {
	if err := c.ensureAdminToken(ctx); err != nil {
		return nil, err
	}
	return c.gocloak.RetrospectToken(ctx, token, c.clientID, c.clientSecret, c.realm)
}

// RefreshToken refreshes an access token using a refresh token
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenResponse, error) {
	token, err := c.gocloak.RefreshToken(ctx, refreshToken, c.clientID, c.clientSecret, c.realm)
	if err != nil {
		return nil, err
	}
	return &domain.TokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
	}, nil
}

// UpdateUser updates user information
func (c *Client) UpdateUser(ctx context.Context, userID string, req domain.UpdateUserRequest) error {
	if err := c.ensureAdminToken(ctx); err != nil {
		return err
	}

	// Get existing user first
	existingUser, err := c.gocloak.GetUserByID(ctx, c.adminToken.AccessToken, c.realm, userID)
	if err != nil {
		return err
	}

	// Update only provided fields
	if req.Email != "" {
		existingUser.Email = gocloak.StringP(req.Email)
	}
	if req.FirstName != "" {
		existingUser.FirstName = gocloak.StringP(req.FirstName)
	}
	if req.LastName != "" {
		existingUser.LastName = gocloak.StringP(req.LastName)
	}

	// Update user in Keycloak
	err = c.gocloak.UpdateUser(ctx, c.adminToken.AccessToken, c.realm, *existingUser)
	if err != nil {
		return err
	}

	// Handle tenant group change if provided
	if req.TenantID != "" {
		// Get current groups
		groups, err := c.gocloak.GetUserGroups(ctx, c.adminToken.AccessToken, c.realm, userID, gocloak.GetGroupsParams{})
		if err != nil {
			logger.ErrorSystem("Failed to get user groups", err, zap.String("userID", userID))
		} else {
			// Remove from all current groups
			for _, group := range groups {
				err = c.gocloak.DeleteUserFromGroup(ctx, c.adminToken.AccessToken, c.realm, userID, *group.ID)
				if err != nil {
					logger.ErrorSystem("Failed to remove user from group", err, zap.String("userID", userID), zap.String("groupID", *group.ID))
				}
			}

			// Add to new tenant group
			tenantID := req.TenantID
			if tenantID == "" {
				tenantID = "general"
			}
			groupID, err := c.GetOrCreateGroup(ctx, tenantID)
			if err != nil {
				logger.ErrorSystem("Failed to get/create tenant group", err, zap.String("tenantID", tenantID))
			} else {
				err = c.AddUserToGroup(ctx, userID, groupID)
				if err != nil {
					logger.ErrorSystem("Failed to add user to tenant group", err, zap.String("userID", userID), zap.String("groupID", groupID))
				}
			}
		}
	}

	return nil
}

// DeleteUser deletes a user from Keycloak
func (c *Client) DeleteUser(ctx context.Context, userID string) error {
	if err := c.ensureAdminToken(ctx); err != nil {
		return err
	}
	return c.gocloak.DeleteUser(ctx, c.adminToken.AccessToken, c.realm, userID)
}

// ListUsers retrieves a list of users with pagination, filtering, and search
func (c *Client) ListUsers(ctx context.Context, req domain.UserListRequest) (*domain.UserListResponse, error) {
	if err := c.ensureAdminToken(ctx); err != nil {
		return nil, err
	}

	// Set defaults
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	// Calculate first result (0-indexed)
	first := (page - 1) * limit

	// Build search params
	params := gocloak.GetUsersParams{
		First: gocloak.IntP(first),
		Max:   gocloak.IntP(limit),
	}

	if req.Search != "" {
		params.Search = gocloak.StringP(req.Search)
	}

	// Get users
	users, err := c.gocloak.GetUsers(ctx, c.adminToken.AccessToken, c.realm, params)
	if err != nil {
		return nil, err
	}

	// Filter by tenant if specified
	var filteredUsers []*gocloak.User
	if req.TenantID != "" {
		// Get group ID for tenant
		groups, err := c.gocloak.GetGroups(ctx, c.adminToken.AccessToken, c.realm, gocloak.GetGroupsParams{
			Search: gocloak.StringP(req.TenantID),
		})
		if err == nil {
			var tenantGroupID string
			for _, g := range groups {
				if *g.Name == req.TenantID {
					tenantGroupID = *g.ID
					break
				}
			}

			if tenantGroupID != "" {
				// Filter users by group membership
				for _, user := range users {
					userGroups, err := c.gocloak.GetUserGroups(ctx, c.adminToken.AccessToken, c.realm, *user.ID, gocloak.GetGroupsParams{})
					if err == nil {
						for _, group := range userGroups {
							if *group.ID == tenantGroupID {
								filteredUsers = append(filteredUsers, user)
								break
							}
						}
					}
				}
			}
		}
	} else {
		filteredUsers = users
	}

	// Convert to domain users
	domainUsers := make([]domain.User, 0, len(filteredUsers))
	for _, u := range filteredUsers {
		domainUsers = append(domainUsers, domain.User{
			ID:        *u.ID,
			Username:  *u.Username,
			Email:     *u.Email,
			FirstName: *u.FirstName,
			LastName:  *u.LastName,
		})
	}

	// Get total count (approximate, Keycloak doesn't provide exact count easily)
	// For now, we'll use the length of filtered results
	// In production, you might want to do a separate count query
	total := len(domainUsers)
	if total == limit && len(users) == limit {
		// Might have more, but we don't know exact count
		// This is a limitation of Keycloak API
		total = limit * page // Approximate
	}

	return &domain.UserListResponse{
		Users: domainUsers,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// ChangePassword changes a user's password after verifying the current password
func (c *Client) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	if err := c.ensureAdminToken(ctx); err != nil {
		return err
	}

	// Get user to get username
	user, err := c.gocloak.GetUserByID(ctx, c.adminToken.AccessToken, c.realm, userID)
	if err != nil {
		return err
	}

	// Verify current password by attempting login
	_, err = c.gocloak.Login(ctx, c.clientID, c.clientSecret, c.realm, *user.Username, currentPassword)
	if err != nil {
		return err // Invalid current password
	}

	// Set new password
	return c.gocloak.SetPassword(ctx, c.adminToken.AccessToken, userID, c.realm, newPassword, false)
}

// SendPasswordResetEmail sends a password reset email to the user
func (c *Client) SendPasswordResetEmail(ctx context.Context, username string) error {
	if err := c.ensureAdminToken(ctx); err != nil {
		return err
	}

	// Find user by username or email
	users, err := c.gocloak.GetUsers(ctx, c.adminToken.AccessToken, c.realm, gocloak.GetUsersParams{
		Username: gocloak.StringP(username),
	})
	if err != nil {
		return err
	}

	if len(users) == 0 {
		// Try searching by email
		users, err = c.gocloak.GetUsers(ctx, c.adminToken.AccessToken, c.realm, gocloak.GetUsersParams{
			Email: gocloak.StringP(username),
		})
		if err != nil {
			return err
		}
		if len(users) == 0 {
			return gocloak.ErrorMessage{Message: "User not found"}
		}
	}

	userID := *users[0].ID

	// Send password reset email using ExecuteActionsEmail
	// The action "UPDATE_PASSWORD" triggers a password reset email
	actions := []string{"UPDATE_PASSWORD"}
	return c.gocloak.ExecuteActionsEmail(ctx, c.adminToken.AccessToken, c.realm, gocloak.ExecuteActionsEmail{
		UserID:  &userID,
		Actions: &actions,
	})
}

// ResetPassword resets a user's password
// Note: In a production system, you'd validate the token from the email link.
// For now, this uses the admin API to set password directly.
// The token parameter is reserved for future token validation.
func (c *Client) ResetPassword(ctx context.Context, username, newPassword string) error {
	if err := c.ensureAdminToken(ctx); err != nil {
		return err
	}

	// Find user by username or email
	users, err := c.gocloak.GetUsers(ctx, c.adminToken.AccessToken, c.realm, gocloak.GetUsersParams{
		Username: gocloak.StringP(username),
	})
	if err != nil {
		return err
	}

	if len(users) == 0 {
		// Try searching by email
		users, err = c.gocloak.GetUsers(ctx, c.adminToken.AccessToken, c.realm, gocloak.GetUsersParams{
			Email: gocloak.StringP(username),
		})
		if err != nil {
			return err
		}
		if len(users) == 0 {
			return gocloak.ErrorMessage{Message: "User not found"}
		}
	}

	userID := *users[0].ID

	// Set new password (temporary=false means user must change on next login)
	return c.gocloak.SetPassword(ctx, c.adminToken.AccessToken, userID, c.realm, newPassword, false)
}

// BulkCreateUsers creates multiple users
func (c *Client) BulkCreateUsers(ctx context.Context, users []domain.User) []domain.BulkOperationResult {
	results := make([]domain.BulkOperationResult, 0, len(users))

	for _, user := range users {
		userID, err := c.CreateUser(ctx, user)
		result := domain.BulkOperationResult{
			UserID: userID,
			Success: err == nil,
		}
		if err != nil {
			result.ErrorMessage = err.Error()
		}
		results = append(results, result)
	}

	return results
}

// BulkDeleteUsers deletes multiple users
func (c *Client) BulkDeleteUsers(ctx context.Context, userIDs []string) []domain.BulkOperationResult {
	results := make([]domain.BulkOperationResult, 0, len(userIDs))

	for _, userID := range userIDs {
		err := c.DeleteUser(ctx, userID)
		result := domain.BulkOperationResult{
			UserID:  userID,
			Success: err == nil,
		}
		if err != nil {
			result.ErrorMessage = err.Error()
		}
		results = append(results, result)
	}

	return results
}

// BulkUpdateUsers updates multiple users
func (c *Client) BulkUpdateUsers(ctx context.Context, updates []domain.BulkUpdateItem) []domain.BulkOperationResult {
	results := make([]domain.BulkOperationResult, 0, len(updates))

	for _, update := range updates {
		err := c.UpdateUser(ctx, update.UserID, update.Update)
		result := domain.BulkOperationResult{
			UserID:  update.UserID,
			Success: err == nil,
		}
		if err != nil {
			result.ErrorMessage = err.Error()
		}
		results = append(results, result)
	}

	return results
}

func (c *Client) Bootstrap(ctx context.Context) error {
	adminUser := os.Getenv("KEYCLOAK_ADMIN")
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "admin"
	}

	// Login to master realm
	token, err := c.gocloak.LoginAdmin(ctx, adminUser, adminPass, "master")
	if err != nil {
		return err
	}

	// 1. Create Realm
	_, err = c.gocloak.GetRealm(ctx, token.AccessToken, c.realm)
	if err != nil {
		// Assume not found
		enabled := true
		r := gocloak.RealmRepresentation{
			Realm:   gocloak.StringP(c.realm),
			Enabled: &enabled,
		}
		_, err = c.gocloak.CreateRealm(ctx, token.AccessToken, r)
		if err != nil {
			return err
		}
		logger.InfoSystem("Created Realm", zap.String("realm", c.realm))
	}

	// 2. Create Client
	clients, err := c.gocloak.GetClients(ctx, token.AccessToken, c.realm, gocloak.GetClientsParams{
		ClientID: gocloak.StringP(c.clientID),
	})
	if err != nil {
		return err
	}

	if len(clients) == 0 {
		enabled := true
		serviceAccounts := true
		standardFlow := false
		directAccess := true

		client := gocloak.Client{
			ClientID:                  gocloak.StringP(c.clientID),
			Secret:                    gocloak.StringP(c.clientSecret),
			Enabled:                   &enabled,
			ServiceAccountsEnabled:    &serviceAccounts,
			StandardFlowEnabled:       &standardFlow,
			DirectAccessGrantsEnabled: &directAccess,
		}
		_, err = c.gocloak.CreateClient(ctx, token.AccessToken, c.realm, client)
		if err != nil {
			return err
		}
		logger.InfoSystem("Created Client", zap.String("client", c.clientID))
	}

	return nil
}
