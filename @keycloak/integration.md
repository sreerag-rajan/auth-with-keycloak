# Keycloak Integration

## Setup
- **Realm**: A dedicated realm for this application (e.g., `my-app-realm`).
- **Client**: A confidential client for the backend service to perform admin operations (Service Accounts enabled).
- **Users**: Managed within the realm.
- **Groups**: Used for Multi-tenancy.

## Capabilities Used
- **Admin REST API**: To create/update/delete users and groups.
- **OpenID Connect**: For token issuance and validation.

## User Attributes
Keycloak supports custom attributes. We can store:
- `profile_image`
- `phone_number`
- Any other custom data as key-value pairs in the user's attributes.
