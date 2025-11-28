package domain

type User struct {
	ID        string `json:"id,omitempty"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"password,omitempty"` // Only for creation
	TenantID  string `json:"tenant_id"`          // Maps to Keycloak Group
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type LoginCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
