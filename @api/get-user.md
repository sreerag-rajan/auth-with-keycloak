# GET /api/v1/users/:id

Get user details by ID.

## Endpoint
```
GET /api/v1/users/:id
```

## Path Parameters
- **id**: User UUID

## Responses

### 200 OK
User found.
```json
{
  "id": "uuid-string",
  "username": "john.doe",
  "email": "john@example.com",
  "first_name": "John",
  "last_name": "Doe"
}
```

### 404 Not Found
User not found.
```json
{
  "error": "User not found"
}
```

### 500 Internal Server Error
Server error.
```json
{
  "error": "error message"
}
```

## Example
```bash
curl http://localhost:9081/api/v1/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
