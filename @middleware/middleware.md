# Middleware

## RequestTrace Middleware
- **Purpose**: Generates a unique `TraceID` for every incoming request.
- **Behavior**:
    - Checks for `X-Trace-ID` header. If present, uses it.
    - If not, generates a new UUID.
    - Sets the `TraceID` in the Gin Context.
    - Adds `X-Trace-ID` to the response headers.
    - Used by the Logger to annotate logs.

## Logging Middleware
- **Purpose**: Logs incoming requests and outgoing responses.
- **Behavior**:
    - Logs request method, path, status code, latency, and TraceID.
    - Categorized as `API` logs.

## Error Handling Middleware
- **Purpose**: Catches errors and formats standardized JSON responses.
