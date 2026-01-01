# Architecture Overview

## System Design

```text
┌─────────────────────────────────────────────────────────────────┐
│                         HTTP CLIENT                             │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                    GIN HTTP SERVER                              │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │             MIDDLEWARE PIPELINE                           │ │
│  │ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐          │ │
│  │ │ Recovery    │ │ RequestID   │ │ Logger      │          │ │
│  │ └─────────────┘ └─────────────┘ └─────────────┘          │ │
│  │ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐          │ │
│  │ │ CORS        │ │ Compression │ │ Response    │          │ │
│  │ └─────────────┘ └─────────────┘ └─────────────┘          │ │
│  │ ┌─────────────┐ ┌─────────────┐                          │ │
│  │ │ Timeout     │ │ RateLimit   │                          │ │
│  │ └─────────────┘ └─────────────┘                          │ │
│  └───────────────────────────────────────────────────────────┘ │
│                             │                                   │
│                             ▼                                   │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │              ROUTER (Route Dispatch)                      │ │
│  └───────────────────────────────────────────────────────────┘ │
│                             │                                   │
│        ┌────────────────────┼────────────────────┐             │
│        ▼                    ▼                    ▼             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐        │
│  │ Handler 1    │  │ Handler 2    │  │ Handler N    │        │
│  │              │  │              │  │              │        │
│  │ ∙ ListItems  │  │ ∙ GetItem    │  │ ∙ ...        │        │
│  │ ∙ CreateItem │  │ ∙ UpdateItem │  │              │        │
│  │ ∙ DeleteItem │  │ ∙ DeleteItem │  │              │        │
│  └──────────────┘  └──────────────┘  └──────────────┘        │
│        │                  │                  │                 │
│        └──────────────────┼──────────────────┘                 │
│                           ▼                                    │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │           SERVICE LAYER (Business Logic)                 │ │
│  └───────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                             │
        ┌────────────────────┼────────────────────┐
        ▼                    ▼                    ▼
    ┌────────┐           ┌────────┐          ┌────────┐
    │DATABASE│           │ CACHE  │          │ EXTERNAL
    │        │           │        │          │ SERVICES
    │PostgreSQL          │ Redis  │          │
    │ MongoDB            │ Memory │          │ APIs
    │ etc.               │        │          │
    └────────┘           └────────┘          └────────┘
```

## Request Flow

```text
1. HTTP Request arrives
   ↓
2. Recovery Middleware (catches panics)
   ↓
3. RequestID Middleware (adds unique ID)
   ↓
4. Logger Middleware (logs request)
   ↓
5. CORS Middleware (handles cross-origin)
   ↓
6. Compression Middleware (prepares compression)
   ↓
7. Response Wrapper Middleware (wraps response)
   ↓
8. Timeout Middleware (sets deadline)
   ↓
9. Rate Limiter Middleware (checks limits)
   ↓
10. Router (dispatches to handler)
   ↓
11. Handler (processes request)
    - Validates input
    - Calls service layer
    - Handles errors
    - Returns response
   ↓
12. Response Wrapper (wraps in consistent format)
   ↓
13. Logger Middleware (logs response)
   ↓
14. HTTP Response sent to client
```

## Package Responsibilities

### `cmd/api/`

### `internal/config/`

### `internal/handler/`

### `internal/middleware/`

### `internal/router/`

### `internal/dto/`

### `pkg/logger/`

### `pkg/errors/`

## Data Flow

### Incoming Request

```go
// 1. Request validation
request := &CreateItemRequest{}
if err := c.ShouldBindJSON(&request); err != nil {
    // Response wrapped by middleware
    c.JSON(400, error)
    return
}

// 2. Business logic
6. Compression Middleware (prepares compression)
7. Response Wrapper Middleware (wraps JSON responses and skips already-wrapped payloads)
8. Timeout Middleware (sets deadline; configured in router, default 30s)
    c.JSON(500, error)
    return
}

// 3. Success response
// Wrapped by response middleware
c.JSON(201, item)
```

### Response Wrapping

```
Raw Response: {"id": 1, "name": "item"}
                      ↓
Response Middleware wraps it:
{
  "success": true,
  "message": "Resource created successfully",
  "data": {
    "id": 1,
    "name": "item"
  }
}
```

## Error Handling Strategy

6. Response (wraps JSON responses in a consistent envelope)
1. Validation Error
   ├─ DTO validation fails
   ├─ Returns 400 Bad Request
   └─ Includes validation details

2. Business Logic Error
   ├─ Service returns custom error
   ├─ Handler maps to HTTP status
   └─ Returns appropriate code

3. System Error
   ├─ Unexpected error occurs
   ├─ Logged with full context
   └─ Returns 500 Internal Server Error

4. Panic Recovery
   ├─ Panic occurs in handler
   ├─ Recovery middleware catches it
   ├─ Logs full stack trace
   └─ Returns 500 Internal Server Error
```

## Configuration Hierarchy

```
1. Default values (in code)
   ↓
2. Environment variables (from .env)
   ↓
3. Config file (.env)
   ↓
Final Config object
```

## Middleware Execution Order

**Request Phase:**

1. Recovery (catches panics)
2. RequestID (adds tracking)
3. Logger (logs requests)
4. CORS (handles cross-origin)
5. Compression (prepares compression)
6. Response (wraps responses)
7. Timeout (sets deadline)
8. RateLimit (limits per IP)
9. **→ Handler execution →**

**Response Phase:**

1. RateLimit (records request)
2. Timeout (checks deadline)
3. Response (wraps response)
4. Compression (compresses if enabled)
5. CORS (sends headers)
6. Logger (logs response)
7. Recovery (no panic, continues)

## Scalability Considerations

### Horizontal Scaling

### Vertical Scaling

### Performance Optimization

## Security Architecture

```
1. Input Validation
   ├─ DTO binding validation
   ├─ Type conversion
   └─ Business rule validation

2. Rate Limiting
   ├─ Per IP address
   ├─ Burst protection
   └─ DDoS mitigation

3. CORS Protection
   ├─ Origin validation
   ├─ Method restriction
   └─ Header filtering

4. Error Handling
   ├─ No stack traces in production
   ├─ Generic error messages
   └─ Detailed logging internally

5. Timeout Protection
   ├─ Request deadline
   ├─ Resource cleanup
   └─ Connection abort
```

## Future Architecture Enhancements

### Database Integration

```
Handler
   ↓
Service
   ↓
Repository (Data access layer)
   ↓
Database
```

### Caching Strategy

```
Handler
   ↓
Cache Check
├─ Cache Hit → Return cached
└─ Cache Miss → Query Service
                   ↓
                Populate Cache
                   ↓
                Return
```

### Authentication/Authorization

```
Request
   ↓
Auth Middleware
├─ Extract token
├─ Validate token
├─ Load user/permissions
└─ Set context
   ↓
Handler (has access to user context)
```

### API Versioning

```
/api/v1/users    → Handler V1
/api/v2/users    → Handler V2
/api/v3/users    → Handler V3
```

## Monitoring & Observability

### Metrics to Track

### Logging Levels

### Distributed Tracing

## Testing Strategy

### Unit Tests

### Integration Tests

### Load Tests
