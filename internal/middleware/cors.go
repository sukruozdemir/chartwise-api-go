package middleware

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/config"
)

// CORS middleware handles Cross-Origin Resource Sharing with enhanced configuration
func CORS(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if origin is allowed
		allowed := false
		allowedOrigin := ""

		for _, allowedOrig := range cfg.CORS.AllowedOrigins {
			trimmed := strings.TrimSpace(allowedOrig)
			if trimmed == "*" {
				allowed = true
				allowedOrigin = "*"
				break
			}
			if trimmed == origin {
				allowed = true
				allowedOrigin = origin
				break
			}
		}

		// Set CORS headers
		if allowed && allowedOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		}

		if cfg.CORS.AllowCredentials {
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		// Set allowed headers
		if len(cfg.CORS.AllowedHeaders) > 0 {
			c.Writer.Header().Set("Access-Control-Allow-Headers", strings.Join(cfg.CORS.AllowedHeaders, ", "))
		}

		// Set allowed methods
		if len(cfg.CORS.AllowedMethods) > 0 {
			c.Writer.Header().Set("Access-Control-Allow-Methods", strings.Join(cfg.CORS.AllowedMethods, ", "))
		}

		// Set max age
		if cfg.CORS.MaxAge > 0 {
			c.Writer.Header().Set("Access-Control-Max-Age", fmt.Sprintf("%d", cfg.CORS.MaxAge))
		}

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
