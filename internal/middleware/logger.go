package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

// LoggerWithInstance creates an HTTP request logger using an existing logger instance
func LoggerWithInstance(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get status code
		statusCode := c.Writer.Status()

		// Build query string
		if raw != "" {
			path = path + "?" + raw
		}

		// Get request ID from context if available
		requestID := c.GetString("request_id")

		log.Info("HTTP Request",
			"request_id", requestID,
			"method", c.Request.Method,
			"path", path,
			"status", statusCode,
			"latency", latency.String(),
			"ip", c.ClientIP(),
			"user-agent", c.Request.UserAgent(),
		)
	}
}

// Logger is deprecated. Use LoggerWithInstance instead.
// Kept for backward compatibility but creates a new logger each time (inefficient).
func Logger() gin.HandlerFunc {
	log := logger.NewLogger()
	return LoggerWithInstance(log)
}
