# API Documentation

## Endpoints

### Auth
- **POST** `/auth/login`
    - **Payload**: `{ "username": "...", "password": "..." }`
    - **Response**: `{ "access_token": "...", "refresh_token": "...", ... }`

### User Management
- **POST** `/users`
    - **Payload**: `{ "username": "...", "email": "...", "password": "...", "tenant_id": "optional-uuid", "first_name": "...", "last_name": "..." }`
    - **Response**: `{ "id": "user-uuid" }`
- **POST** `/users/bulk`
    - **Payload**: `[ { ...user_obj... }, ... ]`
- **GET** `/users`
    - **Query**: `page`, `limit`, `tenant_id` (optional)
    - **Response**: `[ ...users... ]`
- **GET** `/users/:id`
    - **Response**: `{ ...user_details... }`
- **PUT** `/users/:id`
    - **Payload**: `{ ...updates... }`
- **DELETE** `/users/:id`

### Tenant
- **GET** `/tenants/:id/users`
    - **Response**: List of users in the tenant.
