# Health Check Endpoints

The service provides two health check endpoints for monitoring and orchestration.

## Endpoints

### GET /health

**Purpose**: Basic liveness check - indicates if the service is running.

**Response**:
```json
{
  "status": "healthy",
  "service": "auth-service"
}
```

**Status Code**: `200 OK`

**Use Case**: 
- Docker/Kubernetes liveness probes
- Load balancer health checks
- Basic monitoring

**Example**:
```bash
curl http://localhost:9081/health
```

---

### GET /ready

**Purpose**: Readiness check - indicates if the service is ready to accept traffic.

**Response**:
```json
{
  "status": "ready",
  "service": "auth-service",
  "checks": {
    "keycloak": "ok"
  }
}
```

**Status Code**: `200 OK` (ready) or `503 Service Unavailable` (not ready)

**Use Case**:
- Kubernetes readiness probes
- Load balancer routing decisions
- Deployment verification

**Example**:
```bash
curl http://localhost:9081/ready
```

---

## Docker Health Check

The Dockerfile includes an automatic health check:

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT}/health || exit 1
```

**Configuration**:
- **Interval**: 30 seconds between checks
- **Timeout**: 3 seconds per check
- **Start Period**: 10 seconds grace period on startup
- **Retries**: 3 consecutive failures before marking unhealthy

**Check Status**:
```bash
docker ps
# Look for "(healthy)" or "(unhealthy)" in the STATUS column

docker inspect --format='{{.State.Health.Status}}' <container-id>
```

---

## Docker Compose Health Check

The auth-service in docker-compose.yml uses the `/health` endpoint:

```yaml
healthcheck:
  test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:9081/health"]
  interval: 30s
  timeout: 3s
  retries: 3
  start_period: 10s
```

**Benefits**:
- Other services can depend on auth-service being healthy
- Automatic restart if health checks fail
- Visible health status in `docker-compose ps`

---

## Kubernetes Configuration

### Liveness Probe
```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 9081
  initialDelaySeconds: 10
  periodSeconds: 30
  timeoutSeconds: 3
  failureThreshold: 3
```

### Readiness Probe
```yaml
readinessProbe:
  httpGet:
    path: /ready
    port: 9081
  initialDelaySeconds: 5
  periodSeconds: 10
  timeoutSeconds: 3
  failureThreshold: 3
```

---

## Future Enhancements

The `/ready` endpoint can be extended to check:
- Keycloak connectivity (ping Keycloak API)
- Database connectivity (if added)
- External service dependencies
- Cache availability
- Message queue connectivity

Example enhanced readiness check:
```go
func (c *HealthController) Ready(ctx *gin.Context) {
    checks := make(map[string]string)
    allHealthy := true
    
    // Check Keycloak
    if err := checkKeycloak(); err != nil {
        checks["keycloak"] = "unhealthy"
        allHealthy = false
    } else {
        checks["keycloak"] = "ok"
    }
    
    status := http.StatusOK
    if !allHealthy {
        status = http.StatusServiceUnavailable
    }
    
    ctx.JSON(status, gin.H{
        "status": "ready",
        "checks": checks,
    })
}
```
