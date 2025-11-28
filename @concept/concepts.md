# Concepts

## User Management
Users are central entities managed by Keycloak. The service acts as a proxy to manage these users.
- **Attributes**: First Name, Last Name, Email, Username, etc.

## Multi-Tenancy (Tenant Grouping)
Multi-tenancy is implemented using **Keycloak Groups**.
- **Tenant ID**: A unique string (UUID) representing a tenant.
- **Mechanism**:
    - When a user is created with a `tenant_id`, the service checks if a Group with that name/ID exists in Keycloak.
    - If not, the Group is created.
    - The user is added to that Group.
    - If no `tenant_id` is provided, the user may belong to a "General" group or no group, depending on configuration.
- **Verification**: During authentication/authorization checks, we verify if the user is a member of the specified Tenant Group.

## Authentication
- **Login**: Users exchange credentials (username/password) for a JWT (Access Token) via Keycloak.
- **Verification**: The service validates the JWT against Keycloak's public keys (JWKS).

## Event Driven
- Actions trigger events (e.g., `auth.user.create.success`).
- Allows for side-effects (logging, notifications, etc.) without coupling.
