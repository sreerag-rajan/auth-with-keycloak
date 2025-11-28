# POST /api/v1/auth/register

Register a new user in the system.

## Endpoint
```
POST /api/v1/auth/register
```

## Headers
```
Content-Type: application/json
```

## Request Body
```json
{
  "username": "string (required)",
  "email": "string (required)",
  "password": "string (required)",
  "first_name": "string (optional)",
  "last_name": "string (optional)",
  "tenant_id": "string (optional, UUID)"
}
```

### Fields
- **username**: Unique username for the user
- **email**: User's email address
- **password**: User's password (will be hashed)
- **first_name**: User's first name
- **last_name**: User's last name
- **tenant_id**: Tenant/Group ID. If provided, user will be added to that group. If group doesn't exist, it will be created. If omitted, user will be added to "general" group.

## Responses

### 201 Created
User successfully created.
```json
{
  "id": "uuid-string"
}
```

### 400 Bad Request
Invalid request payload.
```json
{
  "error": "error message"
}
```

### 500 Internal Server Error
Server error during user creation.
```json
{
  "error": "error message"
}
```

## Example
```bash
curl -X POST http://localhost:9081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john.doe",
    "email": "john@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe",
    "tenant_id": "tenant-abc-123"
  }'
```

## Events Emitted
- `auth.user.create.success` - When user is created successfully
- `auth.user.create.failed` - When user creation fails
