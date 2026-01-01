# ChartWise API - Project Documentation

## Table of Contents

- [Overview](#overview)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [API Endpoints](#api-endpoints)
- [Architecture](#architecture)
- [Best Practices](#best-practices)
- [Contributing](#contributing)

---

## Overview

ChartWise API is a modern Go REST API built with the Gin framework. It follows Go best practices and is designed to be scalable, maintainable, and production-ready.

### Key Features

- **Clean Architecture**: Organized into clear layers (`cmd`, `internal`, `pkg`)
- **Middleware Stack**: Comprehensive middleware for logging, CORS, compression, rate limiting, and more
- **Error Handling**: Centralized error handling with proper HTTP status codes
- **Configuration Management**: Environment-based configuration using Viper
- **Structured Logging**: Zap logger for high-performance, structured logging
- **Response Wrapping**: Consistent JSON response format across all endpoints
- **Request Tracking**: Unique request ID for every request for better debugging
- **Health Checks**: Built-in health and readiness endpoints

---

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── server.go          # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go          # Configuration management
│   ├── dto/
│   │   └── common.go          # Data Transfer Objects
│   ├── handler/
│   │   └── health.go          # HTTP handlers
│   ├── middleware/
│   │   ├── compression.go     # Gzip compression
│   │   ├── cors.go            # CORS handling
│   │   ├── logger.go          # Request logging
│   │   ├── ratelimit.go       # Rate limiting
│   │   ├── recovery.go        # Panic recovery
│   │   ├── request_id.go      # Request ID tracking
│   │   ├── response.go        # Response wrapper
│   │   ├── timeout.go         # Request timeout
│   │   └── validator.go       # Request validation
│   └── router/
│       └── router.go          # Route configuration
├── pkg/
│   ├── errors/
│   │   └── errors.go          # Error definitions
│   └── logger/
│       └── logger.go          # Logger wrapper
├── go.mod                      # Module definition
├── .env.example                # Example environment variables
└── docs/                       # Documentation
```

---

## Getting Started

### Prerequisites

- Go 1.25.5 or higher
- Git

### Installation

1. **Clone the repository**

   ```bash
   git clone https://github.com/sukruozdemir/chartwise-api-go.git
   cd chartwise-api-go
   ```

2. **Install dependencies**

   ```bash
   go mod download
   go mod tidy
   ```

3. **Create environment configuration**

   ```bash
   cp .env.example .env
   ```

4. **Run the application**
   ```bash
   go run ./cmd/api/server.go
   ```

The API will be available at `http://localhost:8080`

---

## Configuration

Configuration is managed through environment variables. See `.env.example` for all available options.

### Key Configuration Variables

#### Application

- `APP_NAME`: Application name (default: `chartwise-api`)
- `APP_ENV`: Environment (`development`, `production`) (default: `development`)
- `APP_PORT`: Server port (default: `8080`)
- `APP_VERSION`: Application version (default: `1.0.0`)

#### Logging

- `LOG_LEVEL`: Log level (`debug`, `info`, `warn`, `error`, `fatal`) (default: `info`)
- `LOG_FORMAT`: Log format (`json`, `console`) (default: `json`)

#### CORS

- `CORS_ALLOWED_ORIGINS`: Comma-separated list of allowed origins (default: `*`)
- `CORS_ALLOWED_METHODS`: Comma-separated list of allowed HTTP methods
- `CORS_ALLOWED_HEADERS`: Comma-separated list of allowed headers
- `CORS_ALLOW_CREDENTIALS`: Allow credentials in CORS requests (default: `true`)
- `CORS_MAX_AGE`: Max age for CORS preflight cache in seconds (default: `3600`)

#### Server

- `SERVER_READ_TIMEOUT`: Request read timeout (default: `15s`)
- `SERVER_WRITE_TIMEOUT`: Response write timeout (default: `15s`)
- `SERVER_IDLE_TIMEOUT`: Connection idle timeout (default: `60s`)
- `SERVER_SHUTDOWN_TIMEOUT`: Graceful shutdown timeout (default: `10s`)
- `SERVER_MAX_HEADER_BYTES`: Maximum header size in bytes (default: `1048576`)
- `SERVER_ENABLE_COMPRESSION`: Enable gzip compression (default: `true`)

#### Rate Limiting

- `RATE_LIMIT_ENABLED`: Enable rate limiting (default: `true`)
- `RATE_LIMIT_RPS`: Requests per second per IP (default: `100`)
- `RATE_LIMIT_BURST`: Burst capacity per IP (default: `200`)

#### Caching

- `CACHE_ENABLED`: Enable caching (default: `true`)
- `CACHE_TTL`: Cache time-to-live (default: `15m`)
- `CACHE_MAX_SIZE`: Maximum cache size (default: `100`)
- `CACHE_MAX_INSTANCES`: Maximum cache instances (default: `10`)

---

## API Endpoints

### Health & Status

#### Health Check

The application exposes lightweight, root-level health endpoints (recommended for load‑balancers and Kubernetes).

```
GET /healthz
```

**Response:**

```json
{
  "status": "ok",
  "version": "1.0.0",
  "env": "development",
  "name": "chartwise-api"
}
```

Note: the `HealthCheck` handler is registered on the root path `/healthz`. There is no `/api/v1/health` route by default.

#### Readiness Check

```
GET /readyz
```

**Response:**

```json
{
  "ready": true
}
```

Note: the readiness endpoint is registered at `/readyz` (root). The docs previously listed `/api/v1/ready` which is not registered by default.

#### API Information

```
GET /api/v1/info
```

**Response:**

```json
{
  "name": "chartwise-api",
  "version": "1.0.0",
  "environment": "development",
  "api_version": "v1"
}
```

#### Ping

```
GET /api/v1/ping
```

**Response:**

```json
{
  "message": "pong",
  "version": "1.0.0"
}
```

---

## Architecture

### Middleware Stack (Order Matters)

1. **Recovery**: Catches panics and returns 500 error
2. **Request ID**: Adds unique ID to each request
3. **Logger**: Logs all HTTP requests (uses a shared `logger.Logger` instance)
4. **CORS**: Handles cross-origin requests
5. **Compression**: Gzip compression for responses (configurable)
6. **Response**: Wraps JSON responses in a consistent format; skips wrapping for already-wrapped payloads and binary downloads
7. **Timeout**: Sets request processing timeout (default 30s in router)
8. **Rate Limiter**: Limits requests per IP (configurable)

### Error Handling

Errors are handled centrally through `pkg/errors/` and the response middleware. When a non-2xx status code is returned the response middleware will emit a JSON error with at least `error` and `message` fields. The exact status text is used for `error` and a friendly message for `message`.

Example error response produced by the middleware:

```json
{
  "error": "Not Found",
  "message": "Resource not found"
}
```

### Response Format

For JSON responses, the middleware attempts to wrap successful responses into the standard success envelope. If a handler already returns an object that looks like a `SuccessResponse` the middleware will not double-wrap it.

Wrapped success example:

```json
{
  "success": true,
  "message": "Success",
  "data": {}
}
```

Handlers can opt out of wrapping (for file downloads or custom payloads) by setting the `X-Skip-Response-Wrapper: true` response header.

### Request Context

Each request gets:

- **X-Request-ID**: Unique identifier for request tracking
- **Request Timeout**: 30 seconds (configurable)
- **Rate Limit**: Per IP address

---

## Best Practices

### Code Organization

1. **Separation of Concerns**: Each package has a clear responsibility
2. **Internal Package**: Private code goes in `internal/` package
3. **Public Package**: Reusable code goes in `pkg/` package
4. **No Cyclic Dependencies**: Packages are organized to avoid cycles

### Error Handling

1. **Use Custom Errors**: Use errors from `pkg/errors` for consistency
2. **Add Context**: Always provide meaningful error messages
3. **Log Errors**: Use logger to track errors
4. **HTTP Status Codes**: Use appropriate status codes

### Configuration

1. **Environment Variables**: Use `.env` file for local development
2. **Validation**: Configuration is validated on startup
3. **Defaults**: Sensible defaults are provided
4. **Type Safety**: Configuration is strongly typed

### Logging

1. **Structured Logging**: Use structured fields for context
2. **Appropriate Levels**: Use correct log levels (debug, info, warn, error)
3. **Include Request ID**: Always include request ID in logs
4. **Sensitive Data**: Never log passwords, tokens, or PII

### Middleware

1. **Order Matters**: Middleware order affects behavior
2. **Context Values**: Use context to pass data between middleware
3. **Performance**: Keep middleware lightweight and fast
4. **Error Handling**: Handle errors gracefully in middleware

### Testing

1. **Unit Tests**: Test business logic with unit tests
2. **Integration Tests**: Test API endpoints with integration tests
3. **Mock Dependencies**: Use mocking for external dependencies
4. **Table-Driven Tests**: Use table-driven tests for multiple scenarios

---

## Adding New Routes

### 1. Create Handler

```go
// internal/handler/chart.go
func (h *Handler) ListCharts(c *gin.Context) {
    // Implementation here
}
```

### 2. Register Route

```go
// internal/router/router.go
v1 := r.Group("/api/v1")
{
    charts := v1.Group("/charts")
    charts.GET("", h.ListCharts)
}
```

### 3. Handle Errors

```go
if err != nil {
    c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
        Error:   "Internal Server Error",
        Message: err.Error(),
    })
    return
}
```

---

## Adding New Middleware

### 1. Create Middleware Function

```go
// internal/middleware/custom.go
func CustomMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Before handler
        c.Next()
        // After handler
    }
}
```

### 2. Register Middleware

```go
// internal/router/router.go
r.Use(middleware.CustomMiddleware())
```

---

## Environment Setup for Different Scenarios

### Development

```env
APP_ENV=development
LOG_LEVEL=debug
LOG_FORMAT=console
RATE_LIMIT_ENABLED=false
```

### Production

```env
APP_ENV=production
LOG_LEVEL=warn
LOG_FORMAT=json
RATE_LIMIT_ENABLED=true
RATE_LIMIT_RPS=1000
```

### Testing

```env
APP_ENV=test
LOG_LEVEL=error
RATE_LIMIT_ENABLED=false
```

---

## Troubleshooting

### Port Already in Use

Change the `APP_PORT` in `.env` to an available port.

### CORS Issues

Check `CORS_ALLOWED_ORIGINS` configuration. For development, you can use `*`.

### Rate Limiting Too Strict

Adjust `RATE_LIMIT_RPS` and `RATE_LIMIT_BURST` values.

### High Memory Usage

Check `CACHE_MAX_SIZE` and `CACHE_MAX_INSTANCES` configuration.

---

## Future Enhancements

- [ ] Database integration
- [ ] Authentication & JWT
- [ ] API documentation (Swagger/OpenAPI)
- [ ] Request/Response validation middleware
- [ ] Metrics collection (Prometheus)
- [ ] Distributed tracing
- [ ] Unit and integration tests
- [ ] CI/CD pipeline
- [ ] Docker support
- [ ] Kubernetes deployment manifests

---

## Contributing

1. Follow Go code style guidelines
2. Write clear commit messages
3. Add tests for new features
4. Update documentation
5. Ensure all tests pass before submitting

---

## License

Specify your license here

---

## Support

For issues and questions, please create an issue in the repository.
