# Development Guide

## Table of Contents

- [Development Setup](#development-setup)
- [Code Structure](#code-structure)
- [Adding Features](#adding-features)
- [Testing](#testing)
- [Debugging](#debugging)
- [Code Style](#code-style)
- [Git Workflow](#git-workflow)

---

## Development Setup

### Prerequisites

- Go 1.25.5+
- Git
- IDE/Editor (VS Code recommended with Go extension)
- Postman or similar API testing tool (optional)

### Initial Setup

```bash
# Clone repository
git clone https://github.com/sukruozdemir/chartwise-api-go.git
cd chartwise-api-go

# Install dependencies
go mod download
go mod tidy

# Copy environment file
cp .env.example .env

# Run the application
go run ./cmd/api/server.go
```

### VSCode Extensions (Recommended)

- Go (golang.go)
- REST Client (humao.rest-client)
- Error Lens (usernamehw.errorlens)

---

## Code Structure

### Package Organization

```
internal/          # Private code (not importable outside module)
├── config/        # Configuration management
├── dto/           # Data Transfer Objects
├── handler/       # HTTP request handlers
├── middleware/    # HTTP middleware
└── router/        # Route configuration

pkg/              # Public code (reusable utilities)
├── errors/       # Error definitions
└── logger/       # Logging utilities

cmd/              # Executables
└── api/
    └── server.go # Entry point
```

### Design Principles

1. **Single Responsibility**: Each package has one reason to change
2. **Interface Segregation**: Use small, focused interfaces
3. **Dependency Injection**: Inject dependencies, don't create them
4. **Error Wrapping**: Provide context with errors
5. **Logging Context**: Include relevant context in logs

---

## Adding Features

### 1. Add a New Handler

Create a new handler file in `internal/handler/`:

```go
// internal/handler/chart.go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

// ListCharts handles GET /api/v1/charts
func (h *Handler) ListCharts(c *gin.Context) {
    // TODO: Implement
    c.JSON(http.StatusOK, gin.H{
        "charts": []interface{}{},
    })
}

// GetChart handles GET /api/v1/charts/:id
func (h *Handler) GetChart(c *gin.Context) {
    id := c.Param("id")
    // TODO: Implement
    c.JSON(http.StatusOK, gin.H{
        "id": id,
    })
}
```

### 2. Create a DTO for Request/Response

Add to `internal/dto/`:

```go
// internal/dto/chart.go
package dto

type CreateChartRequest struct {
    Name        string `json:"name" binding:"required"`
    Description string `json:"description"`
    Type        string `json:"type" binding:"required"`
}

type ChartResponse struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Type        string `json:"type"`
    CreatedAt   string `json:"created_at"`
}
```

### 3. Register Routes

Update `internal/router/router.go`:

```go
// In SetupRouter function
v1 := r.Group("/api/v1")
{
    // ... existing routes ...

    charts := v1.Group("/charts")
    {
        charts.GET("", h.ListCharts)
        charts.POST("", h.CreateChart)
        charts.GET("/:id", h.GetChart)
        charts.PUT("/:id", h.UpdateChart)
        charts.DELETE("/:id", h.DeleteChart)
    }
}
```

### 4. Add Business Logic

Create a service in `internal/service/` or `pkg/`:

```go
// internal/service/chart.go
package service

import "context"

type ChartService interface {
    GetChart(ctx context.Context, id string) (*Chart, error)
    ListCharts(ctx context.Context) ([]*Chart, error)
}

type chartService struct {
    // Dependencies
}

func (s *chartService) GetChart(ctx context.Context, id string) (*Chart, error) {
    // Implementation
    return nil, nil
}
```

### 5. Inject Dependencies

Update handler initialization:

```go
// In router.go
chartService := service.NewChartService(/* dependencies */)
h := handler.NewHandler(cfg, appLogger)
h.SetChartService(chartService)
```

---

## Testing

### Unit Tests

Create test files alongside source files with `_test.go` suffix:

```go
// internal/handler/chart_test.go
package handler

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestListCharts(t *testing.T) {
    // Arrange
    handler := NewHandler(nil, nil)

    // Act
    // Test listing charts

    // Assert
    assert.Equal(t, true, true)
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with detailed output
go test -v ./...

# Run specific test
go test -run TestListCharts ./...
```

### Integration Tests

```go
// internal/integration_test.go
package integration

import (
    "net/http/httptest"
    "testing"
)

func TestHealthCheck(t *testing.T) {
    // Create test server
    router := setupTestRouter()

    // Make request
    req := httptest.NewRequest("GET", "/healthz", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert
    if w.Code != 200 {
        t.Errorf("Expected 200, got %d", w.Code)
    }
}

// Note: The response middleware wraps JSON responses into a success envelope. If your test expects a raw
// handler payload (for example when returning binary files), set the response header in the handler to
// opt out: `c.Writer.Header().Set("X-Skip-Response-Wrapper", "true")`.
```

---

## Debugging

### Using Delve Debugger

```bash
# Install Delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug application
dlv debug ./cmd/api/server.go

# Set breakpoint
(dlv) break main.main

# Continue execution
(dlv) continue

# Print variable
(dlv) print variable_name

# Step through code
(dlv) next
```

### Using Printf Debugging

```go
import "fmt"

func (h *Handler) ListCharts(c *gin.Context) {
    fmt.Printf("Request: %+v\n", c.Request)
    // ... rest of handler
}
```

### Using Logging

```go
h.logger.Debug("Processing chart request",
    "user_id", userID,
    "filter", filter,
)
```

### VSCode Debugging

Add to `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Connect to Server",
      "type": "go",
      "mode": "debug",
      "request": "launch",
      "program": "${workspaceFolder}/cmd/api/server.go",
      "env": {},
      "args": []
    }
  ]
}
```

---

## Code Style

### Go Code Style Guide

Follow standard Go conventions:

```go
// Use clear, concise names
var count int           // good
var c int              // bad (unless obvious from context)

// Use receiver names consistently
func (h *Handler) Method() {}      // good
func (handler *Handler) Method() {} // verbose

// Group related constants
const (
    StatusActive   = "active"
    StatusInactive = "inactive"
)

// Group related imports
import (
    "encoding/json"
    "fmt"

    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

// Write small, focused functions
func (s *service) GetUser(id string) (*User, error) {
    // Keep it simple and readable
}

// Use table-driven tests
var tests = []struct {
    name     string
    input    string
    expected string
}{
    {"case1", "input1", "expected1"},
    {"case2", "input2", "expected2"},
}
```

### Error Handling

```go
// Always wrap errors with context
if err != nil {
    return fmt.Errorf("failed to fetch user: %w", err)
}

// Use custom error types for different errors
if err != nil {
    if errors.Is(err, ErrNotFound) {
        // Handle not found
    } else if errors.Is(err, ErrValidation) {
        // Handle validation error
    }
}
```

### Logging Best Practices

```go
// Include relevant context
h.logger.Info("User created",
    "user_id", user.ID,
    "email", user.Email,
    "timestamp", time.Now(),
)

// Use appropriate log levels
h.logger.Debug("processing request")   // Development
h.logger.Info("user logged in")        // Important events
h.logger.Warn("cache miss")            // Potential issues
h.logger.Error("failed to save user", "error", err)  // Errors

// Don't log sensitive data
// h.logger.Info("password", password)  // BAD
h.logger.Info("user authentication attempt", "success", true) // GOOD
```

---

## Git Workflow

### Branch Naming

```
feature/feature-name    # New feature
bugfix/bug-name         # Bug fix
docs/documentation      # Documentation
refactor/refactor-name  # Code refactoring
```

### Commit Messages

```
# Good commit messages
feat: Add user authentication endpoint
fix: Correct CORS header handling
docs: Update API documentation
refactor: Extract chart service logic

# Bad commit messages
fixed stuff
updated code
working now
```

### Pull Request Process

1. Create feature branch from `main`
2. Make changes and commit
3. Push to remote
4. Create pull request with:
   - Clear description
   - Related issue number
   - Changes checklist
5. Address review comments
6. Merge when approved

### Pre-commit Checklist

Before committing:

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run ./...

# Run tests
go test ./...

# Check dependencies
go mod tidy
go mod verify

# Build
go build ./cmd/api/server.go
```

---

## Common Development Tasks

### Adding a New Environment Variable

1. Update `.env.example`:

```env
NEW_VAR=value
```

2. Update config struct in `internal/config/config.go`:

```go
type NewConfig struct {
    NewVar string
}
```

3. Load in LoadConfig function:

```go
NewVar: viper.GetString("NEW_VAR"),
```

4. Set default in setDefaults:

```go
viper.SetDefault("NEW_VAR", "default_value")
```

### Adding New Middleware

1. Create file in `internal/middleware/`:

```go
// internal/middleware/custom.go
func Custom() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Before
        c.Next()
        // After
    }
}
```

2. Register in router:

```go
r.Use(middleware.Custom())
```

### Creating a New Package

```bash
# Create package
mkdir -p internal/newpackage

# Create files
touch internal/newpackage/service.go
touch internal/newpackage/types.go
touch internal/newpackage/errors.go

# Add package comment
echo "// Package newpackage handles ..." > internal/newpackage/doc.go
```

---

## Performance Tips

### Profiling

```bash
# CPU profiling
go test -cpuprofile=cpu.prof ./...
go tool pprof cpu.prof

# Memory profiling
go test -memprofile=mem.prof ./...
go tool pprof mem.prof
```

### Benchmarking

```go
func BenchmarkListCharts(b *testing.B) {
    for i := 0; i < b.N; i++ {
        handler.ListCharts(context)
    }
}
```

Run benchmarks:

```bash
go test -bench=. ./...
```

---

## Troubleshooting

### Import Issues

```bash
# Reorganize imports
goimports -w .

# Get missing dependencies
go get -u ./...
```

### Build Issues

```bash
# Clean and rebuild
go clean -cache
go build ./cmd/api/server.go

# Check for deprecated APIs
go vet ./...
```

### Module Issues

```bash
# Tidy dependencies
go mod tidy

# Verify dependencies
go mod verify

# Check for unused
go mod why -m github.com/module/name
```

---

## Additional Resources

- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Gin Framework Documentation](https://github.com/gin-gonic/gin)
- [Zap Logger Documentation](https://github.com/uber-go/zap)
