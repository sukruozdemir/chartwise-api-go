# ChartWise API Architecture Diagram

## System Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                          Client Request                              │
└────────────────────────────┬────────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────────┐
│                     Middleware Pipeline                              │
│  ┌───────────┐ ┌──────────┐ ┌────────┐ ┌──────────┐ ┌───────────┐ │
│  │ Recovery  │→│RequestID │→│ Logger │→│   CORS   │→│Compression│ │
│  └───────────┘ └──────────┘ └────────┘ └──────────┘ └───────────┘ │
│  ┌───────────┐ ┌──────────┐ ┌────────────┐                         │
│  │ Response  │→│ Timeout  │→│RateLimit   │                         │
│  └───────────┘ └──────────┘ └────────────┘                         │
└────────────────────────────┬────────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         Router (Gin)                                 │
│                                                                      │
│  /healthz              → HealthHandler.HealthCheck()                │
│  /readyz               → HealthHandler.Ready()                      │
│  /api/v1/info          → HealthHandler.Info()                       │
│  /api/v1/exchange/:name/symbols → ExchangeHandler.GetSymbols()      │
│                                                                      │
└────────────────────────────┬────────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      Handler Layer (HTTP)                            │
│                                                                      │
│  ┌──────────────────┐              ┌─────────────────────┐          │
│  │  HealthHandler   │              │  ExchangeHandler    │          │
│  ├──────────────────┤              ├─────────────────────┤          │
│  │ - logger         │              │ - logger            │          │
│  │ - healthService  │              │ - exchangeService   │          │
│  ├──────────────────┤              ├─────────────────────┤          │
│  │ HealthCheck()    │              │ GetSymbols()        │          │
│  │ Ready()          │              │ RegisterRoutes()    │          │
│  │ Info()           │              │                     │          │
│  └────────┬─────────┘              └──────────┬──────────┘          │
│           │                                   │                     │
│           │ Calls Service                     │ Calls Service       │
│           ▼                                   ▼                     │
└───────────────────────────────────────────────────────────────────┬─┘
                                                                    │
                                                                    ▼
┌─────────────────────────────────────────────────────────────────────┐
│                   Service Layer (Business Logic)                     │
│                                                                      │
│  ┌──────────────────┐              ┌─────────────────────┐          │
│  │  HealthService   │              │  ExchangeService    │          │
│  ├──────────────────┤              ├─────────────────────┤          │
│  │ - config         │              │ - logger            │          │
│  │ - logger         │              │ - config            │          │
│  ├──────────────────┤              │ - marketsCache      │          │
│  │ GetHealthStatus()│              ├─────────────────────┤          │
│  │ GetReadiness()   │              │ GetSymbols()        │          │
│  │ GetAPIInfo()     │              │ ClearCache()        │          │
│  │                  │              │ - validateType()    │          │
│  │                  │              │ - getMarketsCache() │          │
│  │                  │              │ - processMarkets()  │          │
│  │                  │              │ - filterMarkets()   │          │
│  │                  │              │ - sortMarkets()     │          │
│  └──────────────────┘              └──────────┬──────────┘          │
│                                               │                     │
└───────────────────────────────────────────────┼─────────────────────┘
                                                │
                                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    External Dependencies                             │
│                                                                      │
│  ┌──────────────┐    ┌─────────────┐    ┌──────────────┐           │
│  │     CCXT     │    │   Config    │    │    Cache     │           │
│  │  (Exchanges) │    │   (Viper)   │    │  (sync.Map)  │           │
│  └──────────────┘    └─────────────┘    └──────────────┘           │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## Request Flow Example

### GET /api/v1/exchange/binance/symbols?type=spot

```
1. Client Request
   ↓
2. Middleware Pipeline
   - Recovery: Error handling wrapper
   - RequestID: Generates unique request ID
   - Logger: Logs request details
   - CORS: Handles CORS headers
   - Compression: Compresses response
   - Response: Formats response envelope
   - Timeout: 30s timeout
   - RateLimit: Checks rate limits (100 req/s)
   ↓
3. Router
   - Matches route: /api/v1/exchange/:name/symbols
   - Calls: ExchangeHandler.GetSymbols()
   ↓
4. Handler Layer
   - Extracts params: name="binance", type="spot"
   - Validates input
   - Calls: exchangeService.GetSymbols("binance", "spot", false)
   ↓
5. Service Layer
   - Validates business rules
   - Checks cache (15 min TTL)
   - If cache miss:
     * Calls CCXT to fetch markets
     * Filters markets (USDT quote, active, type=spot)
     * Processes data (build market entries)
     * Sorts by base currency
     * Caches result
   - Returns: ExchangeSymbolsResult
   ↓
6. Handler Layer
   - Wraps in SuccessResponse DTO
   - Returns JSON with 200 status
   ↓
7. Middleware Pipeline (reverse)
   - Response: Wraps in envelope {"success": true, "data": {...}}
   - Compression: Gzips if accepted
   - Logger: Logs response status
   ↓
8. Client Response
```

## Data Flow

```
┌──────────────┐
│   Request    │
└──────┬───────┘
       │
       ▼
┌──────────────────────────────────────┐
│  Handler (HTTP Concerns)             │
│  - Extract params                    │
│  - Validate HTTP input               │
│  - Call service                      │
│  - Format response                   │
└──────┬───────────────────────────────┘
       │
       │ exchangeName: "binance"
       │ filterType: "spot"
       │ shortList: false
       │
       ▼
┌──────────────────────────────────────┐
│  Service (Business Logic)            │
│  - Validate business rules           │
│  - Check cache                       │
│  - Fetch from CCXT                   │
│  - Filter & process                  │
│  - Cache result                      │
└──────┬───────────────────────────────┘
       │
       │ ExchangeSymbolsResult {
       │   Exchange: "binance"
       │   Spot: [{...}, {...}]
       │   Swap: []
       │ }
       │
       ▼
┌──────────────────────────────────────┐
│  Handler (Response Formatting)       │
│  - Wrap in SuccessResponse           │
│  - Set HTTP status                   │
│  - Return JSON                       │
└──────┬───────────────────────────────┘
       │
       │ SuccessResponse {
       │   Success: true
       │   Message: "symbols loaded"
       │   Data: {...}
       │ }
       │
       ▼
┌──────────────┐
│   Response   │
└──────────────┘
```

## Dependency Graph

```
                    main.go
                       │
                       ▼
                  Config Load
                       │
                       ├─────────────────┬──────────────┐
                       ▼                 ▼              ▼
                   Logger          HealthService  ExchangeService
                       │                 │              │
                       ├─────────────────┼──────────────┤
                       ▼                 ▼              ▼
                 HealthHandler    ExchangeHandler
                       │                 │
                       └─────────┬───────┘
                                 ▼
                              Router
                                 │
                                 ▼
                          Middleware Stack
                                 │
                                 ▼
                          HTTP Server
```

## Package Dependencies

```
cmd/api/main.go
    └─→ internal/config
    └─→ internal/router
    └─→ pkg/logger

internal/router/router.go
    └─→ internal/config
    └─→ internal/services
    └─→ internal/handler
    └─→ internal/middleware
    └─→ pkg/logger

internal/handler/*.go
    └─→ internal/services (interfaces)
    └─→ internal/dto
    └─→ pkg/logger
    └─→ pkg/errors

internal/services/*.go
    └─→ internal/config
    └─→ pkg/logger
    └─→ pkg/errors
    └─→ pkg/utils
    └─→ github.com/ccxt/ccxt

pkg/utils/*.go
    └─→ (no internal deps - pure utilities)
```

## Layer Responsibilities

### Handler Layer (HTTP)
- ✅ Extract request parameters
- ✅ Validate HTTP input (bindings)
- ✅ Call appropriate service methods
- ✅ Format HTTP responses
- ✅ Set HTTP status codes
- ✅ Handle HTTP errors
- ❌ NO business logic
- ❌ NO external API calls
- ❌ NO data processing

### Service Layer (Business)
- ✅ Implement business logic
- ✅ Validate business rules
- ✅ Process and transform data
- ✅ Call external APIs (CCXT)
- ✅ Manage caching
- ✅ Handle complex operations
- ❌ NO HTTP concerns
- ❌ NO gin.Context usage
- ❌ NO response formatting

### Utility Layer (Helpers)
- ✅ Reusable functions
- ✅ Type-safe operations
- ✅ Common validations
- ✅ Data transformations
- ❌ NO business logic
- ❌ NO external dependencies
- ❌ NO state management

## Technology Stack

```
┌─────────────────────────────────────┐
│         Application Layer           │
│  - Go 1.21+                         │
│  - Gin Web Framework                │
│  - Custom Service Layer             │
└─────────────────────────────────────┘
          │
          ▼
┌─────────────────────────────────────┐
│         Middleware Layer            │
│  - Recovery                         │
│  - Request ID                       │
│  - Structured Logging               │
│  - CORS                             │
│  - Compression (gzip)               │
│  - Rate Limiting (token bucket)     │
│  - Timeout (30s)                    │
└─────────────────────────────────────┘
          │
          ▼
┌─────────────────────────────────────┐
│       External Libraries            │
│  - CCXT (Exchange APIs)             │
│  - Viper (Configuration)            │
│  - Zap (Logging)                    │
└─────────────────────────────────────┘
```

## Caching Strategy

```
Request → Check Cache → Cache Hit? 
                          │
                    ┌─────┴──────┐
                    │            │
                  YES           NO
                    │            │
                    ▼            ▼
              Return Cached   Fetch Fresh
              Data (Fast)     From CCXT
                    │            │
                    │            ▼
                    │       Process Data
                    │            │
                    │            ▼
                    │       Store in Cache
                    │       (TTL: 15min)
                    │            │
                    └─────┬──────┘
                          │
                          ▼
                    Return Result
```

## Error Handling Flow

```
Service Layer Error
    │
    ├─→ BadRequest (400)
    │     - Invalid parameters
    │     - Validation failures
    │
    ├─→ NotFound (404)
    │     - Resource not found
    │
    ├─→ Internal (500)
    │     - External API failures
    │     - Unexpected errors
    │
    ▼
Handler receives error
    │
    ▼
c.Error(err)
    │
    ▼
Response Middleware
    │
    ├─→ Formats error response
    ├─→ Sets HTTP status code
    ├─→ Logs error details
    │
    ▼
Client receives
{
  "error": "Error Type",
  "message": "Detailed message",
  "details": {...}
}
```

---

**Legend:**
- `→` : Data/Control Flow
- `├─→` : Conditional Branch
- `▼` : Sequential Flow
- `│` : Continuation
