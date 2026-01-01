# Quick Reference Guide

## Getting Started (2 minutes)

```bash
# 1. Clone and setup
git clone <repo>
cd chartwise-api-go
cp .env.example .env

# 2. Run
go run ./cmd/api/server.go

# 3. Test
curl http://localhost:8080/healthz
```

## Common Tasks

### Run the Application

```bash
go run ./cmd/api/server.go
```

### Run Tests

```bash
go test ./...
```

### Build Binary

```bash
go build -o chartwise-api ./cmd/api/server.go
```

### Format Code

```bash
go fmt ./...
```

### Update Dependencies

```bash
go mod tidy
go get -u ./...
```

## API Endpoints

| Method | Path             | Purpose          |
| ------ | ---------------- | ---------------- |
| GET    | `/healthz`       | Liveness probe   |
| GET    | `/readyz`        | Readiness check  |
| GET    | `/api/v1/info`   | API information  |
| GET    | `/api/v1/ping`   | Test endpoint    |
| GET    | `/api/v1/info`   | API information  |
| GET    | `/api/v1/ping`   | Test endpoint    |

## Configuration

Key environment variables:

| Variable               | Default       | Purpose       |
| ---------------------- | ------------- | ------------- |
| `APP_PORT`             | `8080`        | Server port   |
| `APP_ENV`              | `development` | Environment   |
| `LOG_LEVEL`            | `info`        | Log verbosity |
| `RATE_LIMIT_ENABLED`   | `true`        | Rate limiting |
| `CORS_ALLOWED_ORIGINS` | `*`           | CORS origins  |

See `.env.example` for all options.

## Project Structure

```
cmd/          - Entry point (server.go)
internal/     - Private application code
  ├── handler/    - HTTP handlers
  ├── middleware/ - HTTP middleware
  ├── router/     - Route configuration
  ├── config/     - Configuration
  └── dto/        - Data structures
pkg/          - Public utilities
  ├── logger/  - Logging
  └── errors/  - Error handling
docs/         - Documentation
```

## Common Errors & Fixes

### Port already in use

```bash
# Change port in .env
APP_PORT=8081

# Or kill process on port 8080
lsof -i :8080
kill -9 <PID>
```

### Missing .env file

```bash
cp .env.example .env
```

### Dependency issues

```bash
go mod tidy
go mod download
```

## Middleware Stack (in order)

1. Recovery (catches panics)
2. RequestID (adds unique ID)
3. Logger (logs requests using shared logger instance)
4. CORS (handles cross-origin)
5. Compression (gzip, configurable)
6. Response (wraps JSON responses; opt-out with `X-Skip-Response-Wrapper`)
7. Timeout (30 second limit by default)
8. RateLimit (configurable per IP)

## Response Format

**Success:**

```json
{
  "success": true,
  "message": "Success",
  "data": {}
}
```

**Error:**

```json
{
  "error": "Error Type",
  "message": "Description",
  "details": {}
}
```

## Headers

All responses include:

- `X-Request-ID` - Unique request identifier
- `Content-Type` - application/json
- `Content-Encoding` - gzip (if enabled)

## Documentation Files

| File               | Purpose           |
| ------------------ | ----------------- |
| `README.md`        | Project overview  |
| `API_REFERENCE.md` | API documentation |
| `DEVELOPMENT.md`   | Developer guide   |
| `ARCHITECTURE.md`  | System design     |
| `DEPLOYMENT.md`    | Deployment guide  |
| `IMPROVEMENTS.md`  | Change summary    |

## Adding a New Endpoint

1. **Create handler**

   ```go
   func (h *Handler) YourEndpoint(c *gin.Context) {
       c.JSON(200, gin.H{"data": "value"})
   }
   ```

2. **Register route**
   ```go
   v1 := r.Group("/api/v1")
   v1.GET("/endpoint", h.YourEndpoint)
   ```

## Debugging

Check logs:

```bash
# With debug mode
LOG_LEVEL=debug LOG_FORMAT=console go run ./cmd/api/server.go

# With curl verbose
curl -v http://localhost:8080/healthz

# Check request ID
curl -H "X-Request-ID: test-1" http://localhost:8080/healthz
```

## Performance

### Enable compression

```env
SERVER_ENABLE_COMPRESSION=true
```

### Adjust rate limiting

```env
RATE_LIMIT_RPS=1000
RATE_LIMIT_BURST=2000
```

### Adjust timeouts

```env
SERVER_READ_TIMEOUT=5s
SERVER_WRITE_TIMEOUT=5s
```

## Docker

### Build

```bash
docker build -t chartwise-api:latest .
```

### Run

```bash
docker run -p 8080:8080 --env-file .env chartwise-api:latest
```

### With compose

```bash
docker-compose up -d
```

## Git Commands

```bash
# Clone
git clone <repo>

# Create feature branch
git checkout -b feature/your-feature

# Commit
git commit -m "feat: your feature"

# Push
git push origin feature/your-feature

# Create PR on GitHub
```

## Help Resources

- **Main Docs**: `docs/README.md`
- **API Docs**: `docs/API_REFERENCE.md`
- **Dev Guide**: `docs/DEVELOPMENT.md`
- **Architecture**: `docs/ARCHITECTURE.md`
- **Deployment**: `docs/DEPLOYMENT.md`

## Status Check

```bash
# Health check
curl http://localhost:8080/healthz

# API info
curl http://localhost:8080/api/v1/info

# With custom request ID
curl -H "X-Request-ID: trace-1" http://localhost:8080/healthz
```

## Environment Profiles

### Development

```bash
APP_ENV=development
LOG_LEVEL=debug
RATE_LIMIT_ENABLED=false
```

### Production

```bash
APP_ENV=production
LOG_LEVEL=warn
RATE_LIMIT_RPS=1000
```

## Performance Monitoring

**Check request latency:**

```bash
LOG_LEVEL=debug go run ./cmd/api/server.go 2>&1 | grep latency
```

**Monitor goroutines:**

```bash
# Add to main and access via pprof
http://localhost:6060/debug/pprof/goroutine
```

## Next Steps

1. **Read** `docs/README.md` - Complete overview
2. **Setup** Development environment per `docs/DEVELOPMENT.md`
3. **Understand** Architecture in `docs/ARCHITECTURE.md`
4. **Add features** following `docs/DEVELOPMENT.md` examples
5. **Deploy** using `docs/DEPLOYMENT.md`

---

**For detailed information, refer to documentation in `/docs` directory.**
