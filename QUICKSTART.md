# Quick Start Guide

## One-Command Startup

Now you can start everything with a single command:

```bash
docker-compose up -d --build
```

This will:
1. Build the auth-service Docker image
2. Start PostgreSQL
3. Start Keycloak (waits for Postgres to be healthy)
4. Start auth-service (waits for Keycloak to be healthy)

## Initial Setup

The first time you run this, you need to configure Keycloak:

### Option A: Import Pre-configured Realm (Easiest)

1. Wait for all services to start (~60 seconds)
2. Open http://localhost:9080
3. Login with `admin` / `admin`
4. Hover over "Master" → Click "Create Realm"
5. Click "Browse..." and select `@keycloak/realm-export.json`
6. Click "Create"
7. Done! The realm, client, and secret are all configured.

See [@keycloak/import-guide.md](file:///c:/Projects/auth_with_keycloak/@keycloak/import-guide.md) for detailed instructions.

### Option B: Initial Keycloak Setup (First time only)

Wait ~60 seconds for Keycloak to be ready, then:
- Access Keycloak at http://localhost:9080
- Login: `admin` / `admin`
- Create realm: `my-app-realm`
- Create client: `auth-service` (see [@keycloak/setup-instructions.md](file:///c:/Projects/auth_with_keycloak/@keycloak/setup-instructions.md))
- **IMPORTANT**: Grant service account permissions (see Step 5 in setup instructions)
- Update the client secret in `docker-compose.yml`
- Restart: `docker-compose restart auth-service`

## Testing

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

## Viewing Logs

```bash
# All services
docker-compose logs -f

# Just auth-service
docker-compose logs -f auth-service

# Just keycloak
docker-compose logs -f keycloak
```

## Stopping

```bash
docker-compose down
```

## Rebuilding

If you make code changes:
```bash
docker-compose up -d --build auth-service
```
