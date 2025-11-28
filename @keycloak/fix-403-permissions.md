# Fixing 403 Forbidden Error - Service Account Permissions

## Problem
The `auth-service` client is getting "403 Forbidden" when trying to create users because the service account doesn't have the necessary permissions.

## Solution: Grant Admin Permissions to Service Account

### Step 1: Access Keycloak Admin Console
1. Open http://localhost:9080
2. Login with `admin` / `admin`
3. Select `my-app-realm` from the dropdown (top-left)

### Step 2: Navigate to Service Account Roles
1. Click **Clients** in the left sidebar
2. Click on **auth-service**
3. Click on the **Service account roles** tab

### Step 3: Assign Realm Management Roles
1. Click **Assign role** button
2. In the filter dropdown, select **Filter by clients**
3. Find and select these roles:
   - `realm-admin` (or)
   - `manage-users`
   - `view-users`
   - `query-groups`
   - `manage-groups`
4. Click **Assign**

### Alternative: Assign All Realm-Management Roles
For development/testing, you can assign all realm-management roles:
1. Click **Assign role**
2. Filter by clients → **realm-management**
3. Select **realm-admin** (this includes all permissions)
4. Click **Assign**

### Step 4: Verify
1. Restart the auth-service: `docker-compose restart auth-service`
2. Test user creation:
```bash
curl -X POST http://localhost:9082/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User"
  }'
```

## Why This Happens

When you enable "Service Accounts" on a client, Keycloak creates a special user (service account) for that client. This service account needs explicit role assignments to perform admin operations like:
- Creating users
- Managing groups
- Querying users

By default, service accounts have NO permissions, which is why you get 403 Forbidden.

## Minimum Required Roles

For the auth-service to work, the service account needs:
- **manage-users** - Create, update, delete users
- **view-users** - Read user information
- **manage-groups** - Create and manage groups (for multi-tenancy)
- **query-groups** - Search for groups

## Production Recommendation

In production, grant only the minimum required roles instead of `realm-admin` to follow the principle of least privilege.
