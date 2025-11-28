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
