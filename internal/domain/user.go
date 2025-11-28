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

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type UpdateUserRequest struct {
	Email     string `json:"email,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	TenantID  string `json:"tenant_id,omitempty"`
}

type UserListRequest struct {
	Page     int    `form:"page" json:"page"`
	Limit    int    `form:"limit" json:"limit"`
	TenantID string `form:"tenant_id" json:"tenant_id,omitempty"`
	Search   string `form:"search" json:"search,omitempty"`
}

type UserListResponse struct {
	Users []User `json:"users"`
	Total int    `json:"total"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type ForgotPasswordRequest struct {
	Username string `json:"username"` // Can be username or email
}

type ResetPasswordRequest struct {
	Username    string `json:"username"` // Username or email
	Token       string `json:"token"`    // Token from reset email (for validation in future)
	NewPassword string `json:"new_password"`
}

type BulkUserRequest struct {
	Users []User `json:"users"`
}

type BulkUpdateItem struct {
	UserID string            `json:"user_id"`
	Update UpdateUserRequest `json:"update"`
}

type BulkUpdateRequest struct {
	Updates []BulkUpdateItem `json:"updates"`
}

type BulkDeleteRequest struct {
	UserIDs []string `json:"user_ids"`
}

type BulkOperationResult struct {
	UserID      string `json:"user_id,omitempty"`
	Success     bool   `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
}

type BulkUserResponse struct {
	Results []BulkOperationResult `json:"results"`
	Total   int                    `json:"total"`
	Success int                    `json:"success"`
	Failed  int                    `json:"failed"`
}
