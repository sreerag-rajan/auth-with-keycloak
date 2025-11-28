# Auth Service with Keycloak

A microservice-based authentication service built with Go (Gin framework) that wraps Keycloak capabilities for user management and authentication.

## Features

- ✅ User Registration & Authentication
- ✅ Multi-tenancy support via Keycloak Groups
- ✅ Structured logging with 5 levels (TRACE, DEBUG, INFO, WARN, ERROR)
- ✅ Request tracing with unique TraceID
- ✅ Event-driven architecture with internal event emitter
- ✅ Dockerized setup with Docker Compose

## Architecture

### Layers
1. **Controller Layer**: HTTP request handling (Gin)
2. **Application Service Layer**: Business logic and orchestration
3. **Service Layer**: Keycloak wrapper (abstraction)
4. **Repository Layer**: Keycloak Admin API client

### Stack
- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Identity Provider**: Keycloak 24
- **Database**: PostgreSQL 15 (for Keycloak)
- **Logging**: Uber Zap
- **Keycloak Client**: gocloak v13

## Getting Started

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)

### Quick Start

1. **Start all services with Docker Compose**
```bash
docker-compose up -d --build
```

This starts PostgreSQL, Keycloak, and the auth-service automatically.

2. **Initial Keycloak Setup (First time only)**

Wait ~60 seconds for Keycloak to be ready, then:
- Access Keycloak at http://localhost:9080
- Login: `admin` / `admin`
- Create realm: `my-app-realm`
- Create client: `auth-service` (see [@keycloak/setup-instructions.md](file:///c:/Projects/auth_with_keycloak/@keycloak/setup-instructions.md))
- Update the client secret in `docker-compose.yml`
- Restart: `docker-compose restart auth-service`

3. **Test the API**
```bash
curl -X POST http://localhost:9081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username": "testuser", "email": "test@example.com", "password": "password123"}'
```

See [QUICKSTART.md](file:///c:/Projects/auth_with_keycloak/QUICKSTART.md) for detailed instructions.

### Alternative: Local Development

If you prefer to run the Go service locally:
```bash
export KEYCLOAK_URL=http://localhost:9080
export KEYCLOAK_REALM=my-app-realm
export KEYCLOAK_CLIENT_ID=auth-service
export KEYCLOAK_CLIENT_SECRET=<your-client-secret>
export PORT=9081
```

5. **Run the Auth Service**
```bash
go run main.go
```

The service will be available at http://localhost:9081

## API Endpoints

### Authentication

#### Register User
```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "first_name": "Test",
  "last_name": "User",
  "tenant_id": "tenant-1"  // optional
}
```

#### Login
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "password123"
}
```

### User Management

#### Get User
```bash
GET /api/v1/users/:id
```

## Multi-Tenancy

Users can be grouped into tenants using the `tenant_id` field:
- If `tenant_id` is provided during registration, the user is added to that group
- If the group doesn't exist, it's created automatically
- If `tenant_id` is omitted, the user is added to the "general" group
- Groups are managed as Keycloak Groups

## Logging

The service uses structured JSON logging with:
- **Levels**: TRACE, DEBUG, INFO, WARN, ERROR
- **Categories**: SYSTEM (infrastructure), API (request/response)
- **Context**: File, function, line number, trace ID
- **Tags**: For filtering in log aggregation systems (Loki, etc.)

Example log:
```json
{
  "level": "INFO",
  "ts": "2025-11-28T12:58:55.144+0530",
  "caller": "logger/logger.go:95",
  "msg": "Starting Auth Service...",
  "category": "SYSTEM",
  "func": "auth-service/pkg/logger.InfoSystem",
  "file": "C:/Projects/auth_with_keycloak/pkg/logger/logger.go",
  "line": 95
}
```

## Request Tracing

Every request gets a unique `TraceID`:
- Generated automatically or extracted from `X-Trace-ID` header
- Propagated through the entire request lifecycle
- Included in all logs for that request
- Returned in response headers

## Events

The service emits events for key actions:
- `auth.user.create.success`
- `auth.user.create.failed`

Events are handled by an in-memory event emitter. Future integration with message queues (RabbitMQ, Kafka) is planned.

## Docker Deployment

### Build the service
```bash
docker build -t auth-service .
```

### Run with Docker Compose
Update `docker-compose.yml` to include the auth-service:
```yaml
services:
  auth-service:
    build: .
    ports:
      - "9081:9081"
    environment:
      KEYCLOAK_URL: http://keycloak:8080
      KEYCLOAK_REALM: my-app-realm
      KEYCLOAK_CLIENT_ID: auth-service
      KEYCLOAK_CLIENT_SECRET: my-secret-key
      PORT: 9081
    depends_on:
      - keycloak
    networks:
      - auth-net
```

## Configuration

Environment variables:
- `KEYCLOAK_URL`: Keycloak server URL (default: http://localhost:9080)
- `KEYCLOAK_REALM`: Keycloak realm name (default: my-app-realm)
- `KEYCLOAK_CLIENT_ID`: Client ID (default: auth-service)
- `KEYCLOAK_CLIENT_SECRET`: Client secret (default: my-secret-key)
- `KEYCLOAK_ADMIN`: Keycloak admin username (default: admin)
- `KEYCLOAK_ADMIN_PASSWORD`: Keycloak admin password (default: admin)
- `PORT`: Service port (default: 9081)

## Project Structure

```
auth_with_keycloak/
├── @architecture/       # Architecture documentation
├── @concept/           # Concept documentation
├── @keycloak/          # Keycloak integration docs
├── @middleware/        # Middleware documentation
├── @api/               # API endpoint documentation
├── @plan/              # Implementation plan
├── internal/
│   ├── controller/     # HTTP controllers
│   ├── service/        # Business logic
│   ├── infrastructure/ # Keycloak client
│   └── domain/         # Domain models
├── pkg/
│   ├── logger/         # Logging utilities
│   ├── middleware/     # HTTP middleware
│   └── events/         # Event emitter
├── main.go             # Entry point
├── Dockerfile          # Docker build
└── docker-compose.yml  # Docker Compose config
```

## Development

### Run tests
```bash
go test ./...
```

### Format code
```bash
go fmt ./...
```

### Lint
```bash
golangci-lint run
```

## Future Enhancements

- [ ] Additional user CRUD operations (Update, Delete, List)
- [ ] Bulk user operations
- [ ] Token validation middleware
- [ ] Refresh token endpoint
- [ ] Password reset flow
- [ ] Email verification
- [ ] Role-based access control (RBAC)
- [ ] Message queue integration for events
- [ ] Metrics and monitoring
- [ ] API rate limiting
- [ ] Comprehensive test coverage

## License

MIT
