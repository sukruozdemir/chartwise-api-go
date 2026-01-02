# Service Layer Package

This package contains all business logic services for the ChartWise API.

## Services

### ExchangeService
Handles exchange-related operations including fetching trading symbols from cryptocurrency exchanges.

**Interface:**
```go
type ExchangeService interface {
    GetSymbols(exchangeName, filterType string, shortList bool) (*ExchangeSymbolsResult, error)
    ClearCache(exchangeName string)
}
```

**Features:**
- Integration with CCXT for multiple exchanges
- Intelligent caching with configurable TTL
- Filtering by market type (spot/swap)
- Filtering by quote currency (USDT only)
- Sorted output for consistent results
- Short/full data modes

**Usage:**
```go
svc := services.NewExchangeService(logger, config)
result, err := svc.GetSymbols("binance", "spot", false)
```

### HealthService
Provides health check and system status information.

**Interface:**
```go
type HealthService interface {
    GetHealthStatus() *HealthStatus
    GetReadinessStatus() *ReadinessStatus
    GetAPIInfo() *APIInfo
}
```

**Features:**
- Health status checks
- Kubernetes-compatible readiness probes
- API version and metadata
- Extensible for future dependency checks

**Usage:**
```go
svc := services.NewHealthService(config, logger)
health := svc.GetHealthStatus()
```

## Design Principles

1. **Interface-Based**: All services are defined as interfaces for easy mocking and testing
2. **Dependency Injection**: Services receive dependencies through constructors
3. **Single Responsibility**: Each service handles one domain
4. **No HTTP Coupling**: Services are HTTP-agnostic
5. **Error Handling**: Consistent error types from `pkg/errors`
6. **Structured Logging**: All services use structured logging

## Adding New Services

1. Define interface in this package
2. Implement the interface in a private struct
3. Provide a constructor function `NewYourService()`
4. Inject service into handlers via router
5. Document the service in this README

## Testing

Services should be unit tested independently:

```go
func TestExchangeService_GetSymbols(t *testing.T) {
    logger := logger.NewLogger()
    cfg := &config.Config{
        Cache: config.CacheConfig{Enabled: true, TTL: 15 * time.Minute},
    }
    
    svc := services.NewExchangeService(logger, cfg)
    result, err := svc.GetSymbols("binance", "spot", false)
    
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, "binance", result.Exchange)
}
```

## See Also

- [Service Layer Architecture](../../docs/SERVICE_LAYER.md)
- [Quick Reference Guide](../../docs/SERVICE_LAYER_QUICK_REF.md)
- [API Documentation](../../docs/API_REFERENCE.md)
