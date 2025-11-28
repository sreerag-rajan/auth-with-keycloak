# Keycloak Realm Import Guide

This guide shows you how to import the pre-configured realm into Keycloak.

## Method 1: Import via Admin Console (Recommended)

1. **Access Keycloak Admin Console**
   - Open http://localhost:9080
   - Login with `admin` / `admin`

2. **Import the Realm**
   - Hover over "Master" in the top-left corner
   - Click "Create Realm"
   - Click "Browse..." or drag and drop the file
   - Select `realm-export.json` from the `@keycloak` folder
   - Click "Create"

3. **Verify the Import**
   - You should now see "my-app-realm" in the realm dropdown
   - Click "Clients" in the left sidebar
   - You should see "auth-service" client
   - Click on "auth-service" → "Credentials" tab
   - The client secret should be: `my-secret-key`

4. **Done!**
   - Your realm is ready to use
   - The auth-service can now connect to Keycloak
   - No need to update the `.env` file if you're using the default secret

## Method 2: Import via Docker Volume (Advanced)

If you want to import the realm automatically on Keycloak startup:

1. **Update docker-compose.yml**
   ```yaml
   keycloak:
     image: quay.io/keycloak/keycloak:24.0.1
     command: start-dev --import-realm
     volumes:
       - ./@keycloak/realm-export.json:/opt/keycloak/data/import/realm-export.json
     # ... rest of config
   ```

2. **Restart Keycloak**
   ```bash
   docker-compose down
   docker-compose up -d
   ```

## What's Included in the Realm Export?

- ✅ Realm: `my-app-realm`
- ✅ Client: `auth-service` with secret `my-secret-key`
- ✅ Client Configuration:
  - Direct Access Grants: Enabled (for password login)
  - Service Accounts: Enabled (for admin operations)
  - Client Authentication: Enabled
- ✅ Default Group: `general` (for users without tenant_id)
- ✅ Default Roles: `user`, `admin`
- ✅ Security Settings: Brute force protection, password policies

## Customization

If you want to change the client secret:

1. Edit `realm-export.json`
2. Find the `"secret"` field under the `auth-service` client
3. Change `"my-secret-key"` to your desired secret
4. Import the realm
5. Update your `.env` file with the new secret

## Troubleshooting

### "Realm already exists" error
- Delete the existing realm first, or
- Use a different realm name in the JSON file

### Client secret not working
- Make sure the secret in `.env` matches the one in `realm-export.json`
- Default is `my-secret-key`

### Import fails
- Make sure you're using Keycloak 24.x
- Check the JSON file is valid (no syntax errors)
- Try importing via the Admin Console instead of volume mount
