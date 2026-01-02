# ChartWise API - Service Layer Quick Reference

## 🚀 Quick Start

### Run Locally
```bash
go run ./cmd/api/main.go
```

### Build
```bash
go build -o ./bin/api ./cmd/api/main.go
```

### Docker
```bash
docker-compose up --build
```

## 📁 Project Structure

```
chartwise-api-go/
├── cmd/api/main.go              # Application entry point
├── internal/
│   ├── services/                # 🎯 Business logic layer
│   │   ├── exchange_service.go  # Exchange operations
│   │   └── health_service.go    # Health checks
│   ├── handler/                 # HTTP handlers
│   │   ├── exchange.go          # Exchange endpoints
│   │   └── health.go            # Health endpoints
│   ├── dto/                     # Data transfer objects
│   │   ├── common.go
│   │   └── exchange.go
│   ├── middleware/              # HTTP middleware
│   ├── router/                  # Route configuration
│   └── config/                  # Configuration management
└── pkg/
    ├── utils/                   # 🛠️ Utility helpers
    │   ├── string.go
    │   ├── map.go
    │   └── validator.go
    ├── errors/                  # Error handling
    └── logger/                  # Logging wrapper
```

## 🏗️ Architecture Pattern

```
Request → Handler → Service → External API/DB
                ↓
              Response
```

### Responsibilities

| Layer | Responsibilities |
|-------|-----------------|
| **Handler** | HTTP concerns, validation, response formatting |
| **Service** | Business logic, caching, data processing |
| **Utils** | Shared utilities, helpers, validators |

## 🔥 Adding New Features

### 1. Create Service Interface

```go
// internal/services/your_service.go
type YourService interface {
    DoSomething(param string) (*Result, error)
}

type yourService struct {
    logger *logger.Logger
    config *config.Config
}

func NewYourService(log *logger.Logger, cfg *config.Config) YourService {
    return &yourService{logger: log, config: cfg}
}

func (s *yourService) DoSomething(param string) (*Result, error) {
    // Business logic here
    s.logger.Info("doing something", "param", param)
    return &Result{}, nil
}
```

### 2. Create Handler

```go
// internal/handler/your_handler.go
type YourHandler struct {
    logger  *logger.Logger
    service services.YourService
}

func NewYourHandler(log *logger.Logger, svc services.YourService) *YourHandler {
    return &YourHandler{logger: log, service: svc}
}

func (h *YourHandler) HandleEndpoint(c *gin.Context) {
    param := c.Param("param")
    
    result, err := h.service.DoSomething(param)
    if err != nil {
        c.Error(err)
        return
    }
    
    c.JSON(http.StatusOK, dto.SuccessResponse{
        Success: true,
        Data:    result,
    })
}

func (h *YourHandler) RegisterRoutes(rg *gin.RouterGroup) {
    grp := rg.Group("/your-resource")
    grp.GET("/:param", h.HandleEndpoint)
}
```

### 3. Wire Up in Router

```go
// internal/router/router.go
yourService := services.NewYourService(appLogger, cfg)
yourHandler := handler.NewYourHandler(appLogger, yourService)
yourHandler.RegisterRoutes(v1)
```

## 📝 Code Examples

### Service Method Pattern

```go
func (s *service) MethodName(param string) (*Result, error) {
    // 1. Validate input
    if param == "" {
        return nil, errors.BadRequest("param is required")
    }
    
    // 2. Business logic
    s.logger.Debug("processing", "param", param)
    
    // 3. Return result
    return &Result{Data: "processed"}, nil
}
```

### Handler Pattern

```go
func (h *Handler) EndpointName(c *gin.Context) {
    // 1. Extract & validate params
    param := strings.TrimSpace(c.Param("name"))
    
    // 2. Call service
    result, err := h.service.Method(param)
    if err != nil {
        c.Error(err)
        return
    }
    
    // 3. Return response
    c.JSON(http.StatusOK, dto.SuccessResponse{
        Success: true,
        Message: "success",
        Data:    result,
    })
}
```

### Error Handling

```go
// Service layer
if invalid {
    return nil, errors.BadRequest("invalid input")
}

if notFound {
    return nil, errors.NotFound("resource not found")
}

if err != nil {
    return nil, errors.Internal("operation failed", err)
}

// Handler layer
if err != nil {
    c.Error(err)  // Middleware handles formatting
    return
}
```

## 🎯 Current Services

### ExchangeService

**Methods:**
- `GetSymbols(exchangeName, filterType, shortList)` - Get trading symbols
- `ClearCache(exchangeName)` - Clear cache

**Features:**
- CCXT integration
- Smart caching (15min TTL)
- USDT filtering
- Spot/Swap filtering
- Sorted results

**Example:**
```go
result, err := exchangeService.GetSymbols("binance", "spot", false)
```

### HealthService

**Methods:**
- `GetHealthStatus()` - Health check
- `GetReadinessStatus()` - Readiness probe
- `GetAPIInfo()` - API metadata

**Example:**
```go
health := healthService.GetHealthStatus()
```

## 🛠️ Utilities

### String Utils

```go
helper := utils.NewStringHelper()
lower := helper.ToLowerTrimmed("  HELLO  ")  // "hello"
empty := helper.IsEmpty("  ")                 // true
bool := helper.ParseBool("yes", false)        // true
```

### Map Utils

```go
helper := utils.NewMapHelper()
str, ok := helper.GetString(m, "key")
num, ok := helper.GetInt(m, "count")
copy := helper.CopyMap(original)
```

### Validators

```go
validator := utils.NewValidator()
valid := validator.IsValidExchangeType("spot")  // true
valid := validator.IsValidQuoteCurrency("USDT") // true
```

## 📊 API Endpoints

### Health
- `GET /healthz` - Health check
- `GET /readyz` - Readiness check

### API Info
- `GET /api/v1/info` - API information
- `GET /api/v1/ping` - Ping test

### Exchange
- `GET /api/v1/exchange/:name/symbols?type=spot&shortList=true`

**Query Params:**
- `type`: `spot` or `swap` (optional)
- `shortList`: `true` or `false` (optional)

## ⚙️ Configuration

Key environment variables:

```env
# App
APP_NAME=chartwise-api
APP_ENV=development
APP_PORT=8080

# Cache
CACHE_ENABLED=true
CACHE_TTL=15m
CACHE_MAX_SIZE=100

# Rate Limiting
RATE_LIMIT_ENABLED=true
RATE_LIMIT_RPS=100
RATE_LIMIT_BURST=200

# Logging
LOG_LEVEL=info
LOG_FORMAT=json
```

## 🧪 Testing

### Test Service
```go
func TestService(t *testing.T) {
    logger := logger.NewLogger()
    cfg := &config.Config{}
    svc := services.NewService(logger, cfg)
    
    result, err := svc.Method("test")
    assert.NoError(t, err)
    assert.NotNil(t, result)
}
```

### Test Handler
```go
func TestHandler(t *testing.T) {
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    
    handler.Method(c)
    
    assert.Equal(t, http.StatusOK, w.Code)
}
```

## 🚨 Common Patterns

### ✅ DO

```go
// Use interfaces
type Service interface { Method() }

// Inject dependencies
func NewHandler(svc Service) *Handler

// Return errors
return nil, errors.BadRequest("message")

// Use structured logging
logger.Info("event", "key", value)

// Validate in service
if param == "" {
    return nil, errors.BadRequest("required")
}
```

### ❌ DON'T

```go
// Don't access HTTP in services
func (s *service) Method(c *gin.Context)  // ❌

// Don't ignore errors
result, _ := service.Method()  // ❌

// Don't hardcode config
const timeout = 30  // ❌ Use config

// Don't mix concerns
func (h *handler) GetData(c *gin.Context) {
    // Business logic here  // ❌ Use service
}
```

## 📚 Documentation

- [SERVICE_LAYER.md](./SERVICE_LAYER.md) - Complete architecture guide
- [ARCHITECTURE.md](./ARCHITECTURE.md) - System architecture
- [API_REFERENCE.md](./API_REFERENCE.md) - API documentation

## 🎓 Best Practices Summary

1. **Separation**: Keep HTTP logic in handlers, business logic in services
2. **Interfaces**: Use interfaces for flexibility and testing
3. **DI**: Inject dependencies through constructors
4. **Errors**: Use custom error types, handle gracefully
5. **Logging**: Use structured logging with context
6. **Config**: Never hardcode, use config package
7. **Testing**: Unit test services, integration test handlers
8. **Documentation**: Keep docs updated with code changes

---

**Pro Tip**: When in doubt, ask "Is this HTTP-specific?" If yes, it goes in the handler. If no, it goes in the service.
