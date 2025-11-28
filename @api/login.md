# POST /api/v1/auth/login

Authenticate a user and receive access tokens.

## Endpoint
```
POST /api/v1/auth/login
```

## Headers
```
Content-Type: application/json
```

## Request Body
```json
{
  "username": "string (required)",
  "password": "string (required)"
}
```

## Responses

### 200 OK
Authentication successful.
```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIsInR5cCI...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI...",
  "expires_in": 300
}
```

### 400 Bad Request
Invalid request payload.
```json
{
  "error": "error message"
}
```

### 401 Unauthorized
Invalid credentials.
```json
{
  "error": "Invalid credentials"
}
```

### 500 Internal Server Error
Server error during authentication.
```json
{
  "error": "error message"
}
```

## Example
```bash
curl -X POST http://localhost:9081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john.doe",
    "password": "SecurePass123!"
  }'
```

## Token Usage
Use the `access_token` in subsequent requests:
```bash
curl -H "Authorization: Bearer <access_token>" \
  http://localhost:9081/api/v1/users/123
```
