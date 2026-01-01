# Multi-stage Dockerfile optimized for development

# Stage 1: Build stage
FROM golang:1.25.5-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/chartwise-api ./cmd/api

# Stage 2: Development stage (with hot reload support)
FROM golang:1.25.5-alpine AS development

WORKDIR /app

# Install development tools
RUN apk add --no-cache git ca-certificates tzdata

# For development, copy the already-built binary from the builder stage
# and run it. This avoids installing `air` inside the image and keeps
# the development container runnable. Hot-reload can be re-enabled later
# by installing the appropriate `air` binary or running `air` from the host.
COPY --from=builder /app/bin/chartwise-api /usr/local/bin/chartwise-api

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Expose port (default 8080, can be overridden)
EXPOSE 8080

# Run the built binary in development by default
CMD ["chartwise-api"]

# Stage 3: Production stage (minimal image)
FROM alpine:latest AS production

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/bin/chartwise-api .

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run application
CMD ["./chartwise-api"]
