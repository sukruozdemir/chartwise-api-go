package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/config"
	"github.com/sukruozdemir/chartwise-api-go/internal/handler"
	"github.com/sukruozdemir/chartwise-api-go/internal/middleware"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	// Set Gin mode based on environment
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()

	// Initialize logger once, reuse across middleware
	appLogger := logger.NewLoggerWithLevel(cfg.Log.Level, cfg.Log.Format)

	// Global middleware (order matters!)
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.LoggerWithInstance(appLogger))
	r.Use(middleware.CORS(cfg))
	r.Use(middleware.Compression(cfg.Server.EnableCompression))
	r.Use(middleware.Response())
	r.Use(middleware.Timeout(30 * time.Second))

	// Rate limiter (configurable)
	if cfg.RateLimit.Enabled {
		rateLimiter := middleware.NewRateLimiter(
			cfg.RateLimit.RequestsPerSecond,
			cfg.RateLimit.Burst,
		)
		r.Use(rateLimiter.RateLimit())
	}

	// Set app version and environment in context
	r.Use(func(c *gin.Context) {
		c.Set("app_version", cfg.App.Version)
		c.Set("app_env", cfg.App.Env)
		c.Next()
	})

	// Initialize handlers
	h := handler.NewHandler(cfg, appLogger)

	// Root health check routes (standard practice for K8s/health checks)
	r.GET("/healthz", h.HealthCheck)
	r.GET("/readyz", h.Ready)

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// API info
		v1.GET("/info", h.Info)

		// Ping for testing
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "pong",
				"version": c.GetString("app_version"),
			})
		})

		// Exchange routes
		exHandler := &handler.ExchangeHandler{}
		exHandler.RegisterRoutes(v1)

		// TODO: Add your API routes here
		// Example: charts := v1.Group("/charts")
		// charts.GET("", h.ListCharts)
		// charts.POST("", h.CreateChart)
	}

	// 404 handler
	r.NoRoute(handler.NotFoundHandler)
	r.NoMethod(handler.MethodNotAllowedHandler)

	return r
}
