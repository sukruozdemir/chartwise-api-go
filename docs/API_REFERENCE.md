# API Reference Guide

## Request/Response Format

### Response Structure

All API responses are handled by the response middleware which attempts to wrap JSON responses in a consistent envelope. Handlers that already return the success envelope will not be double-wrapped.

#### Success Response (2xx)

```json
{
  "success": true,
  "message": "Success message",
  "data": {
    "key": "value"
  }
}
```

#### Error Response (4xx, 5xx)

```json
{
  "error": "Error Type",
  "message": "Human-readable error message",
  "details": {
    "field": "additional error details"
  }
}
```

### Response Headers

All responses include:

- `X-Request-ID`: Unique request identifier
- `Content-Type`: `application/json` (unless otherwise specified)
- `Content-Encoding`: `gzip` (if compression enabled)
- `Access-Control-*`: CORS headers as configured

### HTTP Status Codes

| Code | Meaning               | Use Case                       |
| ---- | --------------------- | ------------------------------ |
| 200  | OK                    | Successful GET, PUT, PATCH     |
| 201  | Created               | Successful POST                |
| 204  | No Content            | Successful DELETE              |
| 400  | Bad Request           | Invalid request parameters     |
| 401  | Unauthorized          | Missing/invalid authentication |
| 403  | Forbidden             | Insufficient permissions       |
| 404  | Not Found             | Resource doesn't exist         |
| 409  | Conflict              | Resource already exists        |
| 429  | Too Many Requests     | Rate limit exceeded            |
| 500  | Internal Server Error | Server error                   |
| 503  | Service Unavailable   | Service is down                |
| 504  | Gateway Timeout       | Request timeout                |

---

## Endpoint Categories

### Health & System

#### 1. Health Check

```
GET /healthz
```

Lightweight liveness probe intended for load-balancers and orchestration platforms. Registered at the root path `/healthz`.

**Response:**

```json
{
  "status": "ok",
  "version": "1.0.0",
  "env": "development",
  "name": "chartwise-api"
}
```

#### 2. Readiness Check

```
GET /readyz
```

Basic readiness probe; currently returns a static `ready: true`. Hook in dependency checks as needed.

**Response:**

```json
{
  "ready": true
}
```

#### 3. API Information

```http
GET /api/v1/info
```

Returns API metadata and version information.

**Response:**

```json
{
  "success": true,
  "message": "Success",
  "data": {
    "name": "chartwise-api",
    "version": "1.0.0",
    "environment": "development",
    "api_version": "v1"
  }
}
```

#### 4. Ping (Test Endpoint)

```http
GET /api/v1/ping
```

Simple test endpoint to verify API connectivity.

**Response:**

```json
{
  "success": true,
  "message": "Success",
  "data": {
    "message": "pong",
    "version": "1.0.0"
  }
}
```

---

## Common Request Patterns

### Pagination

When API supports pagination, use these query parameters:

```http
GET /api/v1/resources?page=1&page_size=10
```

**Parameters:**

- `page`: Page number (starts at 1) - default: 1
- `page_size`: Items per page (1-100) - default: 10

### Filtering

Filters depend on the endpoint. See endpoint documentation for available filters.

```http
GET /api/v1/resources?filter=value&sort=name
```

### Sorting

```http
GET /api/v1/resources?sort=created_at:desc
```

Prefix field with `-` or `:desc` for descending order.

### Searching

Some endpoints support full-text search:

```http
GET /api/v1/resources?search=query
```

---

## Error Handling

### Common Error Responses

#### Invalid Request

```json
{
  "error": "Bad Request",
  "message": "Invalid request parameters",
  "details": {
    "validation_errors": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ]
  }
}
```

#### Not Found

```json
{
  "error": "Not Found",
  "message": "Resource not found",
  "details": null
}
```

#### Rate Limit Exceeded

```json
{
  "error": "Too Many Requests",
  "message": "Too many requests. Please try again later."
}
```

#### Server Error

```json
{
  "error": "Internal Server Error",
  "message": "An unexpected error occurred"
}
```

---

## Request Tracing

Every request includes a unique `X-Request-ID` header:

```text
X-Request-ID: 550e8400-e29b-41d4-a716-446655440000
```

Use this ID to:

1. Track requests in logs
2. Debug issues
3. Reference in support tickets

You can also pass your own request ID:

```bash
curl -H "X-Request-ID: your-custom-id" http://localhost:8080/healthz
```

---

## Rate Limiting

Rate limiting is applied per IP address.

**Default limits:**

- 100 requests per second per IP
- 200 burst capacity

**Headers included in responses:**

```text
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 99
X-RateLimit-Reset: 1704096000
```

When limit is exceeded:

```http
HTTP/1.1 429 Too Many Requests

{
  "error": "Rate Limit Exceeded",
  "message": "Too many requests. Please try again later."
}
```

---

## Compression

Responses larger than 1KB are automatically compressed with gzip if:

1. Compression is enabled in configuration
2. Client sends `Accept-Encoding: gzip` header

---

## CORS

Cross-Origin Resource Sharing is configured per environment.

**Default in development:**

- Allow all origins (`*`)
- Allow all methods
- Allow common headers
- Allow credentials

**Preflight requests:**
The API handles OPTIONS requests automatically.

---

### Timeouts

- **Request timeout (middleware):** 30 seconds (configured in `internal/router/router.go` by default)
- **Server read/write/idle timeouts:** configurable via `.env` (`SERVER_READ_TIMEOUT`, `SERVER_WRITE_TIMEOUT`, `SERVER_IDLE_TIMEOUT`)

---

## Examples

### Using cURL

**Health check:**

```bash
curl http://localhost:8080/healthz
```

**With custom request ID:**

```bash
curl -H "X-Request-ID: my-request-1" http://localhost:8080/healthz
```

**With gzip compression:**

```bash
curl -H "Accept-Encoding: gzip" http://localhost:8080/healthz | gunzip
```

### Using JavaScript/Fetch

```javascript
const response = await fetch("http://localhost:8080/healthz");
const data = await response.json();
console.log(data);
```

### Using Go

```go
package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

type SuccessResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
}

func main() {
    resp, _ := http.Get("http://localhost:8080/healthz")
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    var result SuccessResponse
    json.Unmarshal(body, &result)

    fmt.Printf("%+v\n", result)
}
```

---

## Version History

### v1.0.0 (Current)

- Initial API version
- Health check endpoints
- Rate limiting
- CORS support
- Structured logging
- Request tracking

---

## Next Steps

- Implement authentication endpoints
- Add resource endpoints
- Add database integration
- Add API documentation with Swagger
- Add metrics and monitoring
