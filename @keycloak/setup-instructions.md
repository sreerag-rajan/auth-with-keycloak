# Keycloak Setup Instructions

Since the automatic Bootstrap is encountering timing issues with Keycloak startup, here's how to set up Keycloak manually:

## Step 1: Access Keycloak Admin Console

1. Open your browser and navigate to: http://localhost:9080
2. Click on "Administration Console"
3. Login with:
   - Username: `admin`
   - Password: `admin`

## Step 2: Create Realm

1. Hover over "Master" in the top-left corner
2. Click "Create Realm"
3. Enter Realm name: `my-app-realm`
4. Click "Create"

## Step 3: Create Client

1. In the left sidebar, click "Clients"
2. Click "Create client"
3. Fill in:
   - **Client type**: OpenID Connect
   - **Client ID**: `auth-service`
4. Click "Next"
5. Enable:
   - **Client authentication**: ON
   - **Authorization**: OFF
   - **Authentication flow**:
     - Standard flow: OFF
     - Direct access grants: ON
     - Service accounts roles: ON
6. Click "Save"

## Step 4: Get Client Secret

1. Go to the "Credentials" tab
2. Copy the "Client secret" value
3. You'll need this for the `KEYCLOAK_CLIENT_SECRET` environment variable

## Step 5: Grant Service Account Permissions ⚠️ IMPORTANT

The service account needs admin permissions to create/manage users:

1. Stay on the **auth-service** client page
2. Click the **Service account roles** tab
3. Click **Assign role**
4. In the filter dropdown, select **Filter by clients**
5. Find **realm-management** and select these roles:
   - `manage-users`
   - `view-users`
   - `manage-groups`
   - `query-groups`
   
   **OR** for simplicity, just assign `realm-admin` (includes all permissions)
6. Click **Assign**

**Without this step, you'll get 403 Forbidden errors when trying to create users!**

## Step 6: Verify Configuration

Your Keycloak is now ready! The auth service should be able to:
- Create users
- Authenticate users
- Manage groups (tenants)

## Environment Variables

Set these before running the auth service:

```bash
export KEYCLOAK_URL=http://localhost:9080
export KEYCLOAK_REALM=my-app-realm
export KEYCLOAK_CLIENT_ID=auth-service
export KEYCLOAK_CLIENT_SECRET=<paste-your-secret-here>
export PORT=9081
```

## Testing

After setup, test with:

```bash
# Register a user
curl -X POST http://localhost:9081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "tenant_id": "tenant-1"
  }'

# Login
curl -X POST http://localhost:9081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

## Troubleshooting

### "Realm does not exist" error
- Make sure you created the realm `my-app-realm` in Step 2
- Verify the `KEYCLOAK_REALM` environment variable matches

### "Invalid client credentials" error
- Check that the client secret is correct
- Verify Service Accounts are enabled for the client

### "Connection refused" error
- Ensure Keycloak is running: `docker ps`
- Check Keycloak logs: `docker logs auth_with_keycloak-keycloak-1`
