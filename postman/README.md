# Postman Collection for Auth Service

This folder contains Postman collection and environment files for testing the Auth Service API.

## Files

- **Auth-Service.postman_collection.json** - Complete API collection with all endpoints
- **Local.postman_environment.json** - Environment variables for local development
- **Docker.postman_environment.json** - Environment variables for Docker deployment

## Import Instructions

### 1. Import Collection

1. Open Postman
2. Click "Import" button (top-left)
3. Drag and drop `Auth-Service.postman_collection.json` or click "Upload Files"
4. Click "Import"

### 2. Import Environment

1. Click "Import" button again
2. Import `Local.postman_environment.json` (or `Docker.postman_environment.json`)
3. Select the environment from the dropdown in the top-right corner

## Collection Structure

### Health Checks
- **GET /health** - Liveness probe
- **GET /ready** - Readiness probe

### Authentication
- **POST /api/v1/auth/register** - Register new user
- **POST /api/v1/auth/register** (No Tenant) - Register user without tenant
- **POST /api/v1/auth/login** - Login and get tokens
- **POST /api/v1/auth/refresh** - Refresh access token using refresh token
- **POST /api/v1/auth/forgot-password** - Request password reset email
- **POST /api/v1/auth/reset-password** - Reset password using token from email
- **PUT /api/v1/auth/change-password** - Change password (requires authentication)

### User Management (All require authentication)
- **GET /api/v1/users** - List users with pagination, filtering, and search
- **GET /api/v1/users/:id** - Get user by ID
- **PUT /api/v1/users/:id** - Update user information
- **DELETE /api/v1/users/:id** - Delete user
- **POST /api/v1/users/bulk** - Bulk create users
- **PUT /api/v1/users/bulk** - Bulk update users
- **DELETE /api/v1/users/bulk** - Bulk delete users

### Examples
- Pre-configured example requests for different scenarios

## Environment Variables

The environment files include:

| Variable | Description | Default |
|----------|-------------|---------|
| `base_url` | Auth service base URL | `http://localhost:9081` |
| `test_username` | Test user username | `testuser` |
| `test_email` | Test user email | `testuser@example.com` |
| `test_password` | Test user password | `password123` |
| `tenant_id` | Default tenant ID | `tenant-1` |
| `user_id` | Auto-populated after registration | - |
| `access_token` | Auto-populated after login | - |
| `refresh_token` | Auto-populated after login | - |

## Usage Flow

### 1. Test Health Endpoints
```
Health Check → Should return 200 OK
Readiness Check → Should return 200 OK
```

### 2. Register a User
```
Register User → Creates user with tenant_id
- Automatically saves user_id to environment
```

### 3. Login
```
Login → Authenticates user
- Automatically saves access_token and refresh_token to environment
```

### 4. Get User Details
```
Get User by ID → Uses saved user_id from environment
- Requires Authorization header with Bearer token
```

### 5. Refresh Token
```
Refresh Token → Uses saved refresh_token to get new access token
- Automatically updates access_token and refresh_token in environment
```

### 6. User Management Operations
```
List Users → Get paginated list with optional filtering/search
Update User → Modify user information
Delete User → Remove user
Bulk Operations → Create/update/delete multiple users at once
- All require Authorization header with Bearer token
```

### 7. Password Management
```
Forgot Password → Request password reset email
Reset Password → Reset password using token
Change Password → Change password for authenticated user (requires current password)
```

## Auto-populated Variables

The collection includes test scripts that automatically populate environment variables:

- **After Registration**: `user_id` is saved
- **After Login**: `access_token` and `refresh_token` are saved

This allows you to run requests in sequence without manually copying values.

## Customization

### Change Test User
Edit the environment variables:
```json
{
  "test_username": "your-username",
  "test_email": "your-email@example.com",
  "test_password": "your-password"
}
```

### Change Tenant
Edit the `tenant_id` variable:
```json
{
  "tenant_id": "your-tenant-id"
}
```

### Use Different Environment
Switch between Local and Docker environments using the dropdown in the top-right corner of Postman.

## Testing Multi-Tenancy

1. Register users with different `tenant_id` values
2. Each user will be added to their respective tenant group
3. Users without `tenant_id` go to the "general" group

Example:
```
User 1: tenant_id = "acme-corp"
User 2: tenant_id = "techstart-inc"
User 3: no tenant_id (goes to "general")
```

## Authentication Flow

Most user management endpoints require authentication. Follow this flow:

1. **Register** a user (or use existing credentials)
2. **Login** to get `access_token` and `refresh_token`
3. Use `access_token` in `Authorization: Bearer <token>` header for protected endpoints
4. When token expires, use **Refresh Token** endpoint to get new tokens

## Troubleshooting

### 401 Unauthorized
- Make sure you've run the Login request first
- Check that `access_token` is populated in the environment
- Verify the Authorization header is set correctly: `Bearer {{access_token}}`
- Token may have expired - use Refresh Token endpoint to get a new one

### 404 Not Found
- Verify the service is running on the correct port
- Check the `base_url` in the environment

### Connection Refused
- Ensure Docker containers are running: `docker-compose ps`
- Check service health: `docker ps` (should show "healthy")

## Tips

1. **Run in Sequence**: Use Postman's Collection Runner to run all requests in order
2. **Save Responses**: Use Postman's "Save Response" feature to keep examples
3. **Duplicate Requests**: Right-click any request to duplicate and modify for testing
4. **Variables**: Use `{{variable_name}}` syntax anywhere in Postman to reference environment variables
