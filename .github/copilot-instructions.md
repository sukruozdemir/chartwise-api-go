# ChartWise API - AI Copilot Instructions

## Architecture Overview

**ChartWise** is a clean-architecture Go REST API using **Gin framework** with strict layer separation:

```
HTTP Request → Middleware Stack → Router → Handler → Service Layer → External APIs
```

### Key Architectural Layers

1. **Middleware Pipeline** (`internal/middleware/`): Recovery, RequestID, Logger, CORS, Compression, Response wrapping, Timeout, RateLimit
2. **HTTP Handlers** (`internal/handler/`): Parse request, validate input, call services, return responses
3. **Service Layer** (`internal/services/`): Business logic, caching, data transformation
4. **DTOs** (`internal/dto/`): Strongly-typed request/response objects
5. **Configuration** (`internal/config/`): Environment-based config via Viper
6. **Error Handling** (`pkg/errors/`): Centralized `AppError` with HTTP status codes

## Development Patterns & Conventions

### Dependency Injection
All services and handlers receive dependencies via constructor functions:
```go
// Always named NewServiceName(logger *Logger, config *Config) ServiceInterface
healthService := services.NewHealthService(cfg, appLogger)
h := handler.NewHandler(appLogger, healthService)
```

### Error Handling
- Use sentinel errors (`errors.BadRequest()`, `errors.NotFound()`)
- Wrap errors with context: `errors.Wrap(err, "additional context")`
- HTTP status codes auto-mapped in middleware
- Example: `errors.BadRequest("exchange name is required")` → HTTP 400

### Logging
- Use injected `*logger.Logger` (Zap-based wrapper)
- Structured logging with key-value pairs: `logger.Info("msg", "key", value)`
- Logger levels: debug, info, warn, error, fatal
- Log format (json/console) configurable via `LOG_FORMAT` env var

### Service Layer Patterns
- All services implement interfaces defined in the same package (e.g., `ExchangeService interface`)
- Use sync.Map for thread-safe caching with expiration
- Example caching pattern in `ExchangeService.getMarketsWithCache()`

### Router Configuration
- Routes registered in `router.SetupRouter()` 
- API versioning via `/api/v1` group
- Health check endpoints at root: `/healthz`, `/readyz` (Kubernetes standard)
- Middleware order matters - defined in `SetupRouter()`

## Adding New Features

### Adding a New HTTP Endpoint
1. Create handler in `internal/handler/` (e.g., `user_handler.go`)
2. Define service interface & implementation in `internal/services/`
3. Create DTOs in `internal/dto/` for request/response
4. Register routes in `router.SetupRouter()` using dependency-injected handler
5. Follow existing pattern: validate input → call service → handle error → return response

### Configuration Management
- Add new config struct in `internal/config/config.go`
- Read from environment variables via `viper.GetString()`, etc.
- Env var naming: `UPPERCASE_WITH_UNDERSCORES`
- Load during startup in `config.LoadConfig()`

## Testing & Running

### Build & Run
```bash
go run ./cmd/api/main.go           # Development mode
go build -o bin/api ./cmd/api/     # Production binary
```

### Docker
```bash
docker build -t chartwise-api .
docker-compose up                  # Full stack with dependencies
```

### Testing API
```bash
curl http://localhost:8080/api/v1/ping
curl http://localhost:8080/api/v1/exchange/symbols?exchange=binance
```

## Project Specifics

- **Main Entry Point**: [cmd/api/main.go](../cmd/api/main.go) - initializes config, logger, router, and HTTP server
- **Router Setup**: [internal/router/router.go](../internal/router/router.go) - middleware order and route registration
- **Error Types**: [pkg/errors/errors.go](../pkg/errors/errors.go) - AppError with HTTP status mapping
- **Exchange Service**: [internal/services/exchange_service.go](../internal/services/exchange_service.go) - CCXT integration, market caching
- **Config Structure**: [internal/config/config.go](../internal/config/config.go) - all environment-based settings

## Important Notes

- **Middleware order matters** - Recovery first, Response wrapper before Timeout
- **Request context**: Each request gets unique RequestID and timeout deadline
- **Rate limiting**: Configurable via `RATE_LIMIT_ENABLED`, `RATE_LIMIT_RPS`, `RATE_LIMIT_BURST`
- **Compression**: Auto-enabled for responses > threshold
- **CORS**: Configurable origins/methods via environment variables
