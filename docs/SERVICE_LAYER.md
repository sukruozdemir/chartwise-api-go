# Service Layer Architecture

## Overview

The service layer provides a clean separation between HTTP handlers and business logic. This architecture ensures:

- **Single Responsibility**: Each layer has a clear purpose
- **Testability**: Services can be tested independently
- **Maintainability**: Business logic is centralized
- **Scalability**: Easy to add new features and services

## Architecture Layers

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Layer (Handlers)                │
│  - Request validation                                   │
│  - Response formatting                                  │
│  - HTTP status codes                                    │
└──────────────────┬──────────────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────────────┐
│                  Service Layer (Business Logic)         │
│  - Business rules                                       │
│  - Data processing                                      │
│  - External API calls                                   │
│  - Caching logic                                        │
└──────────────────┬──────────────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────────────┐
│                    Data Layer (Future)                  │
│  - Database operations                                  │
│  - Data persistence                                     │
│  - Repository pattern                                   │
└─────────────────────────────────────────────────────────┘
```

## Directory Structure

```
internal/
├── services/           # Business logic layer
│   ├── exchange_service.go
│   └── health_service.go
├── handler/           # HTTP request handlers
│   ├── exchange.go
│   └── health.go
├── dto/              # Data Transfer Objects
│   ├── common.go
│   └── exchange.go
└── router/           # Route configuration
    └── router.go

pkg/
├── utils/            # Shared utilities
│   ├── string.go
│   ├── map.go
│   └── validator.go
├── errors/           # Error handling
│   └── errors.go
└── logger/           # Logging wrapper
    └── logger.go
```

## Service Interfaces

### ExchangeService

Handles all exchange-related operations:

```go
type ExchangeService interface {
    GetSymbols(exchangeName, filterType string, shortList bool) (*ExchangeSymbolsResult, error)
    ClearCache(exchangeName string)
}
```

**Features:**
- Fetch trading symbols from exchanges via CCXT
- Smart caching with configurable TTL
- Filter by market type (spot/swap)
- Filter by quote currency (USDT)
- Short/full data mode
- Sorted output by base currency

### HealthService

Provides health check and system status information:

```go
type HealthService interface {
    GetHealthStatus() *HealthStatus
    GetReadinessStatus() *ReadinessStatus
    GetAPIInfo() *APIInfo
}
```

**Features:**
- Health status checks
- Readiness probes (K8s compatible)
- API metadata and version info
- Extensible for future health checks (DB, cache, external services)

## Dependency Injection

Services are initialized in the router with proper DI:

```go
// Initialize services
healthService := services.NewHealthService(cfg, appLogger)
exchangeService := services.NewExchangeService(appLogger, cfg)

// Inject into handlers
h := handler.NewHandler(appLogger, healthService)
exHandler := handler.NewExchangeHandler(appLogger, exchangeService)
```

**Benefits:**
- Loose coupling
- Easy mocking for tests
- Clear dependency graph
- Configuration centralized

## Handler Responsibilities

Handlers should ONLY:
- Extract and validate request parameters
- Call service methods
- Format responses
- Handle HTTP-specific concerns (status codes, headers)

**Example:**

```go
func (h *ExchangeHandler) GetSymbols(c *gin.Context) {
    // 1. Extract parameters
    exchangeName := strings.ToLower(strings.TrimSpace(c.Param("name")))
    filterType := strings.ToLower(c.DefaultQuery("type", ""))
    shortList := c.DefaultQuery("shortList", "false") == "true"
    
    // 2. Call service
    result, err := h.exchangeService.GetSymbols(exchangeName, filterType, shortList)
    if err != nil {
        c.Error(err)
        return
    }
    
    // 3. Return response
    c.JSON(http.StatusOK, dto.SuccessResponse{
        Success: true,
        Message: "symbols loaded successfully",
        Data:    result,
    })
}
```

## Adding New Services

### Step 1: Define Interface

Create interface in `internal/services/`:

```go
type YourService interface {
    DoSomething(param string) (*Result, error)
}
```

### Step 2: Implement Service

```go
type yourService struct {
    logger *logger.Logger
    config *config.Config
}

func NewYourService(log *logger.Logger, cfg *config.Config) YourService {
    return &yourService{
        logger: log,
        config: cfg,
    }
}

func (s *yourService) DoSomething(param string) (*Result, error) {
    // Business logic here
    return result, nil
}
```

### Step 3: Create Handler

Create handler in `internal/handler/`:

```go
type YourHandler struct {
    logger      *logger.Logger
    yourService services.YourService
}

func NewYourHandler(log *logger.Logger, svc services.YourService) *YourHandler {
    return &YourHandler{
        logger:      log,
        yourService: svc,
    }
}

func (h *YourHandler) HandleSomething(c *gin.Context) {
    result, err := h.yourService.DoSomething(param)
    // Handle response
}
```

### Step 4: Register Routes

Update `internal/router/router.go`:

```go
// Initialize service
yourService := services.NewYourService(appLogger, cfg)

// Initialize handler
yourHandler := handler.NewYourHandler(appLogger, yourService)

// Register routes
yourHandler.RegisterRoutes(v1)
```

## Utilities

### String Helper

Located in `pkg/utils/string.go`:

- `ToLowerTrimmed(s string)` - Normalize strings
- `IsEmpty(s string)` - Check empty strings
- `ParseBool(s string, default bool)` - Parse booleans
- `InSlice(needle, haystack)` - Check slice membership

### Map Helper

Located in `pkg/utils/map.go`:

- `GetString(m, key)` - Safe string extraction
- `GetBool(m, key)` - Safe boolean extraction
- `GetInt(m, key)` - Safe integer extraction
- `CopyMap(src)` - Deep copy maps
- `SyncMapToSlice(m)` - Convert sync.Map to slice

### Validator

Located in `pkg/utils/validator.go`:

- `IsValidExchangeType(typ)` - Validate exchange types
- `IsValidQuoteCurrency(quote)` - Validate quote currencies
- `IsActiveMarket(active)` - Check market status

## Best Practices

### 1. Service Layer

✅ **DO:**
- Keep business logic in services
- Return structured data (DTOs)
- Use interfaces for flexibility
- Log important operations
- Handle errors gracefully
- Cache expensive operations
- Validate business rules

❌ **DON'T:**
- Access HTTP context in services
- Return gin.H or gin-specific types
- Hardcode configuration values
- Ignore errors
- Mix HTTP concerns with business logic

### 2. Handler Layer

✅ **DO:**
- Validate HTTP input
- Call service methods
- Format responses consistently
- Use proper HTTP status codes
- Handle errors with middleware

❌ **DON'T:**
- Implement business logic in handlers
- Access databases directly
- Call external APIs directly
- Hardcode response messages
- Duplicate validation logic

### 3. Error Handling

Use the custom error package:

```go
// In services
if err != nil {
    return nil, errors.Internal("failed to fetch data", err)
}

if !valid {
    return nil, errors.BadRequest("invalid parameter")
}

// In handlers
if err != nil {
    c.Error(err)  // Middleware handles the rest
    return
}
```

### 4. Logging

Use structured logging:

```go
s.logger.Info("fetching symbols", "exchange", name)
s.logger.Debug("cache hit", "exchange", name)
s.logger.Error("fetch failed", "error", err)
```

### 5. Configuration

Access config through services:

```go
if s.config.Cache.Enabled {
    // Use cache
}

ttl := s.config.Cache.TTL
```

## Testing Strategy

### Unit Testing Services

```go
func TestExchangeService_GetSymbols(t *testing.T) {
    // Create mock dependencies
    logger := logger.NewLogger()
    cfg := &config.Config{
        Cache: config.CacheConfig{
            Enabled: true,
            TTL: 15 * time.Minute,
        },
    }
    
    // Create service
    svc := services.NewExchangeService(logger, cfg)
    
    // Test
    result, err := svc.GetSymbols("binance", "spot", false)
    assert.NoError(t, err)
    assert.NotNil(t, result)
}
```

### Integration Testing Handlers

```go
func TestExchangeHandler_GetSymbols(t *testing.T) {
    // Create mock service
    mockService := &MockExchangeService{}
    
    // Create handler
    handler := handler.NewExchangeHandler(logger, mockService)
    
    // Create test context
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    
    // Test
    handler.GetSymbols(c)
    assert.Equal(t, http.StatusOK, w.Code)
}
```

## Performance Considerations

### Caching

The exchange service implements smart caching:

- Cache key: Exchange name
- TTL: Configurable via `CACHE_TTL`
- Eviction: Automatic on expiry
- Manual clear: `ClearCache(exchangeName)`

### Concurrency

Services are safe for concurrent use:

- `sync.Map` for thread-safe caching
- No shared mutable state
- Goroutine-safe logging

### Memory Management

- Pre-allocated slices with capacity hints
- Efficient map operations
- Minimal allocations in hot paths

## Future Improvements

1. **Repository Layer**: Add database abstraction
2. **Context Propagation**: Pass context.Context through layers
3. **Metrics**: Add Prometheus metrics in services
4. **Tracing**: Implement distributed tracing
5. **Circuit Breaker**: Add resilience patterns
6. **Retry Logic**: Implement exponential backoff
7. **Rate Limiting**: Per-service rate limits
8. **Batch Operations**: Support bulk operations

## Migration Guide

### From Old Handler to New Service Architecture

**Before:**
```go
// Handler with business logic
func (h *Handler) GetData(c *gin.Context) {
    // Extract params
    // Business logic here
    // Database calls
    // External API calls
    // Return response
}
```

**After:**
```go
// Service with business logic
func (s *service) GetData(param string) (*Result, error) {
    // Business logic here
    // Database calls
    // External API calls
    return result, nil
}

// Handler calls service
func (h *Handler) GetData(c *gin.Context) {
    param := c.Param("name")
    result, err := h.service.GetData(param)
    if err != nil {
        c.Error(err)
        return
    }
    c.JSON(http.StatusOK, dto.SuccessResponse{Data: result})
}
```

## Conclusion

This service layer architecture provides:

- ✅ Clean separation of concerns
- ✅ Testable business logic
- ✅ Maintainable codebase
- ✅ Scalable design
- ✅ Professional structure
- ✅ Industry best practices

For questions or improvements, please refer to the project documentation or create an issue.
