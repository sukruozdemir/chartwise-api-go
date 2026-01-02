package services

import (
	"github.com/sukruozdemir/chartwise-api-go/internal/config"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

// HealthService defines the interface for health check operations
type HealthService interface {
	GetHealthStatus() *HealthStatus
	GetReadinessStatus() *ReadinessStatus
	GetAPIInfo() *APIInfo
}

// HealthStatus represents the health status of the application
type HealthStatus struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Env     string `json:"env"`
	Name    string `json:"name"`
}

// ReadinessStatus represents the readiness status of the application
type ReadinessStatus struct {
	Ready            bool `json:"ready"`
	DatabaseReady    bool `json:"database_ready,omitempty"`
	CacheReady       bool `json:"cache_ready,omitempty"`
	ExternalServices bool `json:"external_services_ready,omitempty"`
}

// APIInfo represents API metadata and information
type APIInfo struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Env        string `json:"environment"`
	APIVersion string `json:"api_version"`
}

type healthService struct {
	config *config.Config
	logger *logger.Logger
}

// NewHealthService creates a new health service instance
func NewHealthService(cfg *config.Config, log *logger.Logger) HealthService {
	return &healthService{
		config: cfg,
		logger: log,
	}
}

// GetHealthStatus returns the current health status
func (s *healthService) GetHealthStatus() *HealthStatus {
	return &HealthStatus{
		Status:  "ok",
		Version: s.config.App.Version,
		Env:     s.config.App.Env,
		Name:    s.config.App.Name,
	}
}

// GetReadinessStatus checks if the application is ready to serve requests
func (s *healthService) GetReadinessStatus() *ReadinessStatus {
	// TODO: Implement actual readiness checks
	// For now, we'll always return ready
	// In a real application, you would check:
	// - Database connectivity
	// - Cache availability
	// - External service dependencies
	// - Any other critical dependencies

	readiness := &ReadinessStatus{
		Ready: true,
	}

	// Future: Add actual health checks
	// readiness.DatabaseReady = s.checkDatabase()
	// readiness.CacheReady = s.checkCache()
	// readiness.ExternalServices = s.checkExternalServices()

	return readiness
}

// GetAPIInfo returns API metadata and information
func (s *healthService) GetAPIInfo() *APIInfo {
	return &APIInfo{
		Name:       s.config.App.Name,
		Version:    s.config.App.Version,
		Env:        s.config.App.Env,
		APIVersion: "v1",
	}
}

// Future methods for actual health checks:

// checkDatabase would verify database connectivity
// func (s *healthService) checkDatabase() bool {
//     // Ping database
//     return true
// }

// checkCache would verify cache connectivity
// func (s *healthService) checkCache() bool {
//     // Ping cache
//     return true
// }

// checkExternalServices would verify external service availability
// func (s *healthService) checkExternalServices() bool {
//     // Check external APIs
//     return true
// }
