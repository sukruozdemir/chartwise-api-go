# ChartWise API - AI Copilot Instructions

## Architecture Overview

**ChartWise** is a clean-architecture Go REST API using **Gin framework** with strict layer separation:

```
HTTP Request → Middleware Stack → Router → Handler → Service Layer → External APIs (CCXT)
```

### Key Architectural Layers

1. **Middleware Pipeline** (`internal/middleware/`): Recovery, RequestID, Logger, CORS, Compression, Response wrapping, Timeout, RateLimit
2. **HTTP Handlers** (`internal/handler/`): Parse/validate request params, call services, return wrapped responses
3. **Service Layer** (`internal/services/`): Business logic, CCXT integration, market caching, data transformation
4. **DTOs** (`internal/dto/`): Strongly-typed request/response objects with Gin binding tags
5. **Configuration** (`internal/config/`): Environment-based config via Viper (see defaults in `setDefaults()`)
6. **Error Handling** (`pkg/errors/`): Centralized `AppError` with HTTP status codes, CCXT error mapping

## Development Patterns & Conventions

### Dependency Injection
All services and handlers receive dependencies via constructor functions (never store global singletons):
```go
// Always named NewXxx(dependencies...) Interface
healthService := services.NewHealthService(cfg, appLogger)
h := handler.NewHandler(appLogger, healthService)
exHandler := handler.NewExchangeHandler(appLogger, exchangeService)
```

### Request Handling in Handlers
1. **Extract path parameters**: `c.Param("name")` - normalize with `strings.ToLower()`, `strings.TrimSpace()`
2. **Extract query parameters**: `c.Query("key")` or `c.DefaultQuery("key", "default")`
3. **Parse integers**: Use `fmt.Sscanf()` for manual parsing or define DTO with binding tags
4. **Validate early**: Return error before calling service layer using `errors.BadRequest()`
5. **Return wrapped responses**: All endpoints return `dto.SuccessResponse{Success, Message, Data}` (auto-wrapped by middleware)

Example from `ExchangeHandler.FetchOHLCV()`:
```go
exchangeName := strings.ToLower(strings.TrimSpace(c.Param("exchange")))
dataCount := 0
if _, err := fmt.Sscanf(c.Query("data_count"), "%d", &dataCount); err != nil {
    c.Error(errors.BadRequest("data_count must be integer"))
    return
}
result, err := h.exchangeService.FetchOHLCV(...)
c.JSON(http.StatusOK, dto.SuccessResponse{...})
```

### Response Wrapper Middleware
All responses auto-wrapped by `middleware.Response()`. Returns consistent JSON:
```json
{"success": true, "message": "...", "data": {...}}  // 2xx responses
{"error": "...", "message": "...", "details": {...}} // error responses
```

### Handler Registration Pattern
Handlers implement `RegisterRoutes(rg *gin.RouterGroup)` to self-register their endpoints:
```go
func (h *ExchangeHandler) RegisterRoutes(rg *gin.RouterGroup) {
    grp := rg.Group("/exchange")
    grp.GET("", h.GetAvailableExchanges)
    grp.GET("/:exchange/symbols", h.GetSymbols)
}
```
Then in router setup: `exHandler.RegisterRoutes(v1)` (see [router.go](../internal/router/router.go#L47))

### Error Handling
- Use sentinel errors: `errors.BadRequest()`, `errors.NotFound()`, `errors.InternalServer()`, `errors.CCXTError()`
- CCXT errors auto-mapped to HTTP status codes via `errors.CCXTError(ccxtErr)`
- Pass errors to Gin context: `c.Error(err)` - middleware handles wrapping
- Wrap with context: `errors.Wrap(err, "operation context")` preserves status code

### Logging
- Use injected `*logger.Logger` (Zap-based wrapper from `pkg/logger`)
- Structured key-value pairs: `s.logger.Info("msg", "key1", val1, "key2", val2)`
- Logger levels: debug, info, warn, error, fatal
- Format (json/console) set via `LOG_FORMAT` env var

### Service Layer Patterns
- All services define interface + implementation struct in same package
- Thread-safe caching via `sync.Map` with TTL expiration (check `getMarketsWithCache()`)
- Example: `ExchangeService.getMarketsWithCache()` caches market data with `CacheConfig.TTL` (default 15m)
- For large data fetches: use `FetchDataWithLookbackParallel()` for 3-5x speedup vs sequential

### Router Configuration
- Routes registered in `router.SetupRouter()` at [internal/router/router.go](../internal/router/router.go)
- Middleware order is critical: Recovery → RequestID → Logger → CORS → Compression → Response wrapper → Timeout → RateLimit
- API versioning via `/api/v1` group (routes under this path)
- Health check endpoints: `/healthz`, `/readyz` (Kubernetes-standard at root)
- Rate limiting configurable: `RATE_LIMIT_ENABLED`, `RATE_LIMIT_RPS`, `RATE_LIMIT_BURST`

## Adding New Features

### Adding a New HTTP Endpoint
1. **Define DTOs** in `internal/dto/` with Gin binding tags:
   ```go
   type GetSymbolsRequest struct {
       ExchangeName string `uri:"exchange" binding:"required"`
       Symbol       string `form:"symbol" binding:"required"`
   }
   ```
2. **Create handler** in `internal/handler/xxx_handler.go` with `RegisterRoutes()` method
3. **Define service interface** in `internal/services/xxx_service.go` (interface + implementation struct)
4. **Inject dependencies** in handler constructor via DI in `router.SetupRouter()`
5. **Handler implementation**:
   - Extract params: `c.Param()`, `c.Query()`, validate input
   - Call service: `h.service.Operation()`
   - Return wrapped response: `c.JSON(http.StatusOK, dto.SuccessResponse{Success: true, Data: result})`
   - On error: `c.Error(err)` - middleware wraps it

### Configuration Management
- Add new config struct field in [internal/config/config.go](../internal/config/config.go) (line 10-20)
- Set default in `setDefaults()` function via `viper.SetDefault()`
- Load in `LoadConfig()` via `viper.GetString()`, `viper.GetInt()`, etc.
- Naming convention: `UPPERCASE_WITH_UNDERSCORES` (e.g., `CACHE_TTL`, `OHLCV_DEFAULT_LIMIT`)
- Use typed config struct to access: `cfg.OHLCV.DefaultLimit`, `cfg.Cache.TTL`

### Adding CCXT Integration
- CCXT instances created dynamically: `ccxt.DynamicallyCreateInstance(name, make(map[string]any))`
- Always call `exchange.LoadMarkets()` before accessing market data
- Market data is `*sync.Map` where keys are symbol strings
- Wrap CCXT errors: `errors.CCXTError(err)` auto-maps to appropriate HTTP status codes
- For bulk data: use `FetchDataWithLookbackParallel()` in exchange service for performance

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

### Critical Files
- **Main Entry Point**: [cmd/api/main.go](../cmd/api/main.go) - initializes config, logger, router, and HTTP server
- **Router Setup**: [internal/router/router.go](../internal/router/router.go) - middleware order and route registration
- **Error Types**: [pkg/errors/errors.go](../pkg/errors/errors.go) - AppError with HTTP status mapping, CCXT error handling
- **Exchange Service**: [internal/services/exchange_service.go](../internal/services/exchange_service.go) - CCXT integration, market caching
- **Parallel Fetching**: [internal/services/exchange_service_parallel.go](../internal/services/exchange_service_parallel.go) - optimized OHLCV data retrieval
- **Config Structure**: [internal/config/config.go](../internal/config/config.go) - all environment-based settings with defaults
- **DTOs**: [internal/dto/exchange.go](../internal/dto/exchange.go) - request/response objects with validation tags
- **Response Middleware**: [internal/middleware/response.go](../internal/middleware/response.go) - auto-wraps all responses in consistent format

### Important Implementation Details
- **Middleware Order**: Recovery → RequestID → Logger → CORS → Compression → Response → Timeout → RateLimit (order critical!)
- **Request Context**: Each request gets unique RequestID (via `ctx.Set("request_id", ...)`) and timeout deadline
- **Rate Limiting**: Per-IP token bucket via `middleware.RateLimiter` (configurable RPS and burst)
- **Response Wrapping**: All 2xx responses wrapped in `{success, message, data}`, errors in `{error, message, details}`
- **Cache Key Format**: Exchange name is key in `sync.Map`, values are `*cachedMarkets` with TTL expiry
- **CCXT Symbol Format**: Full symbol is `"BASE/QUOTE"` (e.g., `"BTC/USDT"`), type is either `"spot"` or `"swap"`
- **Timeframe Strings**: Valid values are `1m, 5m, 15m, 30m, 1h, 4h, 1d, 1w, 1M` (must match CCXT)

## Important Notes

- **Middleware Order Matters** - Recovery first, Response wrapper before Timeout/RateLimit
- **Always Use Constructor DI** - Never use global singletons; inject config, logger, services through constructors
- **Extract & Validate Early** - In handlers, validate query/path params and return `c.Error()` before calling services
- **String Normalization** - Path params should use `strings.ToLower(strings.TrimSpace())` for case-insensitive matching
- **Error Passing** - Use `c.Error(err)` in handlers; middleware wraps it properly based on HTTP status code
- **Request Context** - Access request ID via `c.GetString("request_id")` for tracing; add to logs
- **Service Return Types** - Services return interface types (e.g., `ExchangeService interface`), not concrete structs
- **Gin Binding Tags** - DTOs use `uri:`, `form:`, `json:` tags with `binding:` for validation
- **Rate Limiting** - Configured per IP via token bucket; adjust `RATE_LIMIT_RPS` and `RATE_LIMIT_BURST` in config
- **Compression** - Automatic for responses > threshold; disable with `SERVER_ENABLE_COMPRESSION=false`
- **CORS** - Configurable via `CORS_ALLOWED_ORIGINS`, `CORS_ALLOWED_METHODS`, `CORS_ALLOWED_HEADERS`
- **Parallel Data Fetching** - Use `FetchDataWithLookbackParallel()` for 500+ candles (3-5x faster than sequential)

