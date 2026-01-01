## Docker & Deployment Workflow

### Local Development

- Run directly with Go:
  ```bash
  go run ./cmd/api/server.go
  ```
- Use `.env` for environment variables (see `.env.example`).
- For rapid iteration, use Docker Compose with hot reload (see below).

### Docker Compose

- Development workflow uses the `development` target in the Dockerfile and mounts the source code for live reload via [Air](https://github.com/cosmtrek/air).
- Start with:
  ```bash
  ````instructions
  # ChartWise API — Copilot Instructions (concise)

  - **Purpose:** Get an AI agent productive quickly: how the app is wired, common edits, run/build commands, and where to look for patterns.

  - **Run / Build:**
    - Install deps: `go mod download && go mod tidy`
    - Run locally: `go run ./cmd/api/server.go`
    - Build: `go build -o ./bin/api ./cmd/api/server.go`
    - Docker dev: `docker-compose up --build` (uses Air for hot reload). See Dockerfile targets for `development` and `production`.

  - **High-level architecture:**
    - Entry: [cmd/api/server.go](cmd/api/server.go#L1) boots config → logger → router.
    - Routing: [internal/router/router.go](internal/router/router.go#L1) registers middleware and route groups (look for `SetupRouter`).
    - Handlers: `internal/handler/*` use a `*Handler` receiver that holds `config` and `logger`.
    - Middleware: `internal/middleware/` implements response wrapping, timeouts, request IDs, logging, CORS, compression, and rate-limiting.
    - Utilities: app errors and logger wrapper live in `pkg/errors` and `pkg/logger`.

  - **Critical patterns to follow (examples):**
    - Middleware order matters: Recovery → RequestID → Logger → CORS → Compression → Response → Timeout → RateLimit (see `SetupRouter`).
    - Error handling: handlers push errors with `c.Error(...)` using `pkg/errors` AppError helpers. See `pkg/errors/errors.go` for constructors.
    - Responses: success/error envelope produced by `internal/middleware/response.go` (handlers call `c.JSON` or `c.Error`).
    - Config: uses Viper in `internal/config/config.go` — prefer env-driven config keys described there.

  ````instructions
  # ChartWise API — Copilot Instructions (concise)

  - **Purpose:** Get an AI agent productive quickly: how the app is wired, common edits, run/build commands, and where to look for patterns.

  - **Run / Build:**
    - Install deps: `go mod download && go mod tidy`
    - Run locally: `go run ../cmd/api/server.go`
    - Build: `go build -o ./bin/api ../cmd/api/server.go`
    - Docker dev: `docker-compose up --build` (uses Air for hot reload). See Dockerfile targets for `development` and `production` in the repo root.

  - **High-level architecture:**
    - Entry: [cmd/api/server.go](../cmd/api/server.go#L1) boots config → logger → router.
    - Routing: [internal/router/router.go](../internal/router/router.go#L1) registers middleware and route groups (look for `SetupRouter`).
    - Handlers: `../internal/handler/*` use a `*Handler` receiver that holds `config` and `logger`.
    - Middleware: `../internal/middleware/` implements response wrapping, timeouts, request IDs, logging, CORS, compression, and rate-limiting.
    - Utilities: app errors and logger wrapper live in [pkg/errors](../pkg/errors) and [pkg/logger](../pkg/logger).

  - **Critical patterns to follow (examples):**
    - Middleware order matters: Recovery → RequestID → Logger → CORS → Compression → Response → Timeout → RateLimit (see `SetupRouter`).
    - Error handling: handlers push errors with `c.Error(...)` using `../pkg/errors` AppError helpers (see `../pkg/errors/errors.go`).
    - Responses: success/error envelope produced by `../internal/middleware/response.go` (handlers call `c.JSON` or `c.Error`).
    - Config: uses Viper in [internal/config/config.go](../internal/config/config.go) — prefer env-driven config keys described there.

  - **When adding features:**
    - Add service/business logic in a new `service` package (not present yet) and inject into handlers.
    - Add handler in `internal/handler/NAME.go` with `func (h *Handler) YourAction(c *gin.Context)` and register its route in `SetupRouter` under `/api/v1`.

  - **Quick code examples from repo:**
    - Validate and return error pattern: `if err := c.ShouldBindJSON(&req); err != nil { c.Error(errors.New(http.StatusBadRequest, err.Error(), nil)); return }`
    - Return success: `c.JSON(http.StatusOK, result)` (response middleware wraps format).

  - **Env & runtime flags:**
    - `.env` is supported; Docker uses `--env-file` and `docker-compose` mounts.
    - Toggleable behaviors: `RATE_LIMIT.ENABLED`, `REQUESTS_PER_SECOND`, `BURST`, and `LOG.FORMAT` (json|console).

  - **Files to inspect first when changing behavior:**
    - Router/middleware: [internal/router/router.go](../internal/router/router.go#L1) and `../internal/middleware/*.go`.
    - Config: [internal/config/config.go](../internal/config/config.go#L1).
    - Error helpers: [pkg/errors/errors.go](../pkg/errors/errors.go#L1).
    - Entrypoint: [cmd/api/server.go](../cmd/api/server.go#L1).

  - **Non-obvious conventions:**
    - Handlers use `c.Error()` + AppError types instead of returning HTTP directly — rely on response middleware.
    - No DB/repository layer yet; prefer adding a `service` + `repository` package rather than placing business logic in handlers.

  Please review and tell me if you want more examples, other file links, or a longer developer workflow section.
  ````
