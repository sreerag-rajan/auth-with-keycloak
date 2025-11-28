# Architecture

## Stack
- **Language**: Go (Golang)
- **Web Framework**: Gin
- **Identity Provider**: Keycloak
- **Database**: PostgreSQL (for Keycloak)
- **Containerization**: Docker, Docker Compose

## Architectural Layers
The service follows a 4-layered architecture:

1.  **Controller Layer**: Handles HTTP requests, validation, and response formatting.
2.  **Application Service Layer**: Contains business logic, coordinates between different services (e.g., Auth, Events), and handles flow control.
3.  **Service Layer (Keycloak Wrapper)**: Abstracts Keycloak specific logic.
4.  **Repository Layer (Keycloak Client)**: Direct interaction with Keycloak Admin API.

## Logging & Tracing
- **Logging**: Structured logging with 5 levels (TRACE, DEBUG, INFO, WARN, ERROR).
- **Tracing**: RequestTrace middleware generates a unique `TraceID` for every request, propagated through the context.

## Event System
- Internal Event Emitter for decoupling actions (e.g., `auth.user.create.success`).
- Future-proofed for external Queue integration.
