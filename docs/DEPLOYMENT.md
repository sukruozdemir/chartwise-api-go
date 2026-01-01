# Deployment & Operations Guide

## Table of Contents

- [Deployment](#deployment)
- [Environment Setup](#environment-setup)
- [Health & Monitoring](#health--monitoring)
- [Troubleshooting](#troubleshooting)
- [Performance Tuning](#performance-tuning)
- [Scaling](#scaling)

---

## Deployment

### Local Development

```bash
# Clone and setup
git clone <repository>
cd chartwise-api-go
cp .env.example .env

# Run
go run ./cmd/api/server.go
```

**Environment (.env for development):**

```env
APP_ENV=development
LOG_LEVEL=debug
LOG_FORMAT=console
RATE_LIMIT_ENABLED=false
```

### Docker Deployment

Create `Dockerfile`:

```dockerfile
FROM golang:1.25.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/api/server.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/server .
COPY .env.example .env

EXPOSE 8080

CMD ["./server"]
```

Build and run:

```bash
docker build -t chartwise-api:latest .
docker run -p 8080:8080 --env-file .env chartwise-api:latest
```

### Docker Compose

Create `docker-compose.yml`:

```yaml
version: "3.8"

services:
  api:
    build: .
    ports:
      - "8080:8080"
    environment:
      - APP_ENV=development
      - LOG_LEVEL=info
      - LOG_FORMAT=json
    env_file:
      - .env
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/healthz"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 10s

  # Add other services here (database, cache, etc.)
```

Run:

```bash
docker-compose up -d
docker-compose logs -f api
docker-compose down
```

### Binary Deployment

Build the binary:

```bash
go build -o chartwise-api ./cmd/api/server.go
```

Deploy:

```bash
# Copy binary to server
scp chartwise-api user@server:/opt/chartwise-api/

# SSH into server
ssh user@server

# Make executable
chmod +x /opt/chartwise-api/chartwise-api

# Create service file
sudo nano /etc/systemd/system/chartwise-api.service
```

Create systemd service:

```ini
[Unit]
Description=ChartWise API Service
After=network.target

[Service]
Type=simple
User=api
WorkingDirectory=/opt/chartwise-api
EnvironmentFile=/opt/chartwise-api/.env
ExecStart=/opt/chartwise-api/chartwise-api
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Manage service:

```bash
# Enable and start
sudo systemctl enable chartwise-api
sudo systemctl start chartwise-api

# Check status
sudo systemctl status chartwise-api

# View logs
sudo journalctl -u chartwise-api -f
```

---

## Environment Setup

### Development Environment

```env
APP_ENV=development
LOG_LEVEL=debug
LOG_FORMAT=console
RATE_LIMIT_ENABLED=false
SERVER_IDLE_TIMEOUT=5m
CACHE_ENABLED=false
```

**Characteristics:**

- Verbose logging
- Readable log format
- No rate limiting
- Longer timeouts
- Cache disabled

### Staging Environment

```env
APP_ENV=staging
LOG_LEVEL=info
LOG_FORMAT=json
RATE_LIMIT_ENABLED=true
RATE_LIMIT_RPS=500
CORS_ALLOWED_ORIGINS=https://staging.example.com
```

**Characteristics:**

- Moderate logging
- JSON format
- Rate limiting enabled
- Specific CORS origins
- Caching enabled

### Production Environment

```env
APP_ENV=production
LOG_LEVEL=warn
LOG_FORMAT=json
RATE_LIMIT_ENABLED=true
RATE_LIMIT_RPS=1000
RATE_LIMIT_BURST=2000
SERVER_ENABLE_COMPRESSION=true
CORS_ALLOWED_ORIGINS=https://app.example.com,https://www.example.com
CORS_ALLOW_CREDENTIALS=false
```

**Characteristics:**

- Minimal logging (warn+)
- JSON format
- Strict rate limiting
- Specific CORS origins
- Compression enabled
- Optimized timeouts

### Environment Variable Validation

All required variables are validated on startup. If validation fails:

```
Failed to load config: APP_PORT is required
```

Check `.env.example` for all available variables.

---

## Health & Monitoring

### Health Check Endpoints

#### Kubernetes Liveness Probe

```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 10
  timeoutSeconds: 5
  failureThreshold: 3
```

#### Kubernetes Readiness Probe

```yaml
readinessProbe:
  httpGet:
    path: /readyz
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
  timeoutSeconds: 3
  failureThreshold: 3
```

#### Manual Health Checks

```bash
# Liveness
curl http://localhost:8080/healthz

# Readiness
curl http://localhost:8080/readyz

# Full health info
curl http://localhost:8080/api/v1/info
```

### Monitoring Metrics

Key metrics to monitor:

```
1. Request Rate
   - Requests per second
   - Requests by endpoint
   - Requests by method

2. Response Time
   - P50 latency
   - P95 latency
   - P99 latency
   - Max latency

3. Error Rate
   - 4xx errors
   - 5xx errors
   - Errors by type

4. Rate Limiting
   - Requests rejected
   - Throttled IPs
   - Peak rate

5. Resource Usage
   - Memory consumption
   - Goroutine count
   - CPU usage

6. Availability
   - Uptime percentage
   - Request success rate
```

### Logging for Operations

Log output example:

```json
{
  "time": "2024-01-01T12:00:00.000Z",
  "level": "info",
  "msg": "HTTP Request",
  "method": "GET",
  "path": "/healthz",
  "status": 200,
  "latency": "2.5ms",
  "ip": "192.168.1.1",
  "user-agent": "curl/7.64.1",
  "X-Request-ID": "550e8400-e29b-41d4-a716-446655440000"
}
```

Use request ID for:

- Correlating logs
- Debugging issues
- Performance analysis
- Incident investigation

---

## Troubleshooting

### Common Issues

#### Application Won't Start

**Error:** `bind: address already in use`

```bash
# Find process using port
lsof -i :8080

# Kill process
kill -9 <PID>

# Or change port in .env
APP_PORT=8081
```

**Error:** `Failed to load config: APP_NAME is required`

```bash
# Create .env file
cp .env.example .env

# Ensure it has required variables
```

**Error:** `panic: listen and serve`

```bash
# Check port permissions
sudo lsof -i :8080

# Run with sudo if port < 1024
sudo go run ./cmd/api/server.go
```

#### High Memory Usage

**Diagnosis:**

```bash
# Monitor memory
watch -n 1 'ps aux | grep chartwise'

# Check goroutines in logs
# Look for growing goroutine count
```

**Solutions:**

- Reduce `CACHE_MAX_SIZE`
- Reduce `CACHE_MAX_INSTANCES`
- Enable request rate limiting
- Reduce request timeout

#### Slow Response Times

**Diagnosis:**

```bash
# Check latency in logs
cat logs/app.log | grep latency | sort -t' ' -k3 -rn

# Monitor during load
curl -w "@curl-format.txt" http://localhost:8080/healthz
```

**Solutions:**

- Check CPU usage
- Check memory pressure
- Review slow queries (when DB added)
- Increase `SERVER_WRITE_TIMEOUT`
- Check network latency

#### High Error Rate

**Diagnosis:**

```bash
# Count error responses
curl -s http://localhost:8080/healthz -w "%{http_code}\n"

# Check logs for errors
grep "level.*error" logs/app.log
```

**Solutions:**

- Check service dependencies
- Verify configuration
- Review recent code changes
- Check rate limiting settings

#### Rate Limiting Too Strict

**Check current limits:**

```env
RATE_LIMIT_RPS=100      # Current setting
RATE_LIMIT_BURST=200    # Burst capacity
```

**Adjust for your load:**

```bash
# Calculate needed capacity
# If you have 10 servers with 100 req/sec each
# You need at least 1000 req/sec per server

RATE_LIMIT_RPS=1000
RATE_LIMIT_BURST=2000
```

### Debug Mode

Enable debug logging:

```env
LOG_LEVEL=debug
LOG_FORMAT=console
```

Output will be more verbose and human-readable:

```
time=2024-01-01T12:00:00.000Z level=debug msg="HTTP Request" method=GET path="/healthz" ...
```

### Request Tracing

Track a specific request:

```bash
# Make request with custom ID
curl -H "X-Request-ID: my-trace-1" http://localhost:8080/healthz

# Find all logs for that request
grep "my-trace-1" logs/app.log
```

---

## Performance Tuning

### Configuration Optimization

#### For High-Traffic Scenarios

```env
# Increase limits
RATE_LIMIT_RPS=5000
RATE_LIMIT_BURST=10000

# Optimize timeouts
SERVER_READ_TIMEOUT=5s
SERVER_WRITE_TIMEOUT=5s
SERVER_IDLE_TIMEOUT=30s

# Enable compression
SERVER_ENABLE_COMPRESSION=true

# Optimize logging
LOG_LEVEL=warn
```

#### For Low-Latency Requirements

```env
# Reduce timeouts
SERVER_READ_TIMEOUT=3s
SERVER_WRITE_TIMEOUT=3s
SERVER_IDLE_TIMEOUT=10s

# Disable compression for small responses
SERVER_ENABLE_COMPRESSION=false

# Optimize rate limiting
RATE_LIMIT_RPS=10000
RATE_LIMIT_BURST=20000
```

#### For Resource-Constrained Environments

```env
# Conservative settings
RATE_LIMIT_RPS=100
RATE_LIMIT_BURST=200
CACHE_ENABLED=false
LOG_LEVEL=error
```

### Load Testing

Use Apache Bench:

```bash
# Simple load test
ab -n 10000 -c 100 http://localhost:8080/api/v1/ping

# With custom header
ab -n 10000 -c 100 -H "X-Request-ID: test" http://localhost:8080/api/v1/ping
```

Use wrk:

```bash
# Build wrk
git clone https://github.com/wg/wrk.git
cd wrk && make

# Load test
./wrk -t4 -c100 -d30s http://localhost:8080/healthz

# With Lua script
./wrk -t4 -c100 -d30s -s script.lua http://localhost:8080/healthz
```

### Profiling

CPU profiling:

```bash
# Add to main function
import _ "net/http/pprof"

// In init or main
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()

# Access profiles
http://localhost:6060/debug/pprof/
```

Memory profiling:

```bash
# Get heap profile
curl http://localhost:6060/debug/pprof/heap > heap.prof

# Analyze
go tool pprof heap.prof
```

---

## Scaling

### Horizontal Scaling

For multiple instances, you need:

1. **Load Balancer** (NGINX, HAProxy, AWS ELB)

```nginx
upstream api {
    server 10.0.0.1:8080;
    server 10.0.0.2:8080;
    server 10.0.0.3:8080;
}

server {
    location / {
        proxy_pass http://api;
        proxy_set_header X-Request-ID $request_id;
    }
}
```

2. **Distributed Rate Limiting** (needs Redis)

```go
// TODO: Implement Redis-based rate limiting
// Currently per-instance rate limiting only
```

3. **Shared Configuration** (environment variables or config service)

```bash
# All instances use same configuration
APP_NAME=chartwise-api
APP_VERSION=1.0.0
```

### Kubernetes Deployment

Example `k8s-deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: chartwise-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: chartwise-api
  template:
    metadata:
      labels:
        app: chartwise-api
    spec:
      containers:
        - name: api
          image: chartwise-api:latest
          ports:
            - containerPort: 8080
          env:
            - name: APP_ENV
              value: "production"
            - name: LOG_LEVEL
              value: "warn"
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 10
          readinessProbe:
            httpGet:
              path: /readyz
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
          resources:
            requests:
              memory: "128Mi"
              cpu: "100m"
            limits:
              memory: "512Mi"
              cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: chartwise-api
spec:
  selector:
    app: chartwise-api
  ports:
    - port: 80
      targetPort: 8080
  type: LoadBalancer
```

Deploy:

```bash
kubectl apply -f k8s-deployment.yaml
```

### Database Connection Pooling

When database is added:

```go
// Configure connection pool
sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(25)
sqlDB.SetMaxIdleConns(5)
sqlDB.SetConnMaxLifetime(5 * time.Minute)
```

Adjust based on:

- Expected concurrent requests
- Database capacity
- Memory constraints

### Caching Strategy

When caching is needed:

```
Request
  ↓
Check Cache
├─ Hit → Return (fast)
└─ Miss → Query Service
         ├─ Update Cache
         └─ Return
```

Configuration:

```env
CACHE_ENABLED=true
CACHE_TTL=15m
CACHE_MAX_SIZE=1000
CACHE_MAX_INSTANCES=10
```

Adjust based on:

- Data freshness requirements
- Memory available
- Hit rate expectations

---

## Maintenance

### Regular Tasks

**Daily:**

- Monitor error rates
- Check uptime
- Review slow requests

**Weekly:**

- Review logs for patterns
- Check rate limiting stats
- Verify backups

**Monthly:**

- Performance analysis
- Capacity planning
- Security audit

### Backup Strategy

Backup configuration:

```bash
# Backup .env file
cp .env /backups/env-$(date +%Y%m%d).bak

# Backup database (when added)
pg_dump -U user dbname | gzip > /backups/db-$(date +%Y%m%d).sql.gz
```

### Security Updates

Stay current with dependencies:

```bash
# Check for updates
go get -u ./...

# Review security advisories
go list -m all | grep -i "security\|vulnerability"

# Update vulnerable packages
go get -u package/name
```

---

## Runbook Templates

### Incident Response

1. **Identify issue**

   - Check logs for errors
   - Review health endpoints
   - Check system resources

2. **Assess impact**

   - Error rate percentage
   - Affected endpoints
   - User impact

3. **Mitigate**

   - Restart service if needed
   - Adjust rate limiting
   - Scale up instances

4. **Root cause analysis**

   - Review logs in detail
   - Check for code changes
   - Verify configuration

5. **Implement fix**
   - Deploy patch
   - Monitor metrics
   - Verify resolution
