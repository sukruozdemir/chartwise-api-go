package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/config"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	config *config.Config
	logger *logger.Logger
}

// NewHandler creates a new handler instance
func NewHandler(cfg *config.Config, log *logger.Logger) *Handler {
	return &Handler{
		config: cfg,
		logger: log,
	}
}

// HealthCheck handles health check endpoint
// @Summary Health Check
// @Description Returns health status of the API
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} dto.SuccessResponse
// @Router /healthz [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	healthData := gin.H{
		"status":  "ok",
		"version": h.config.App.Version,
		"env":     h.config.App.Env,
		"name":    h.config.App.Name,
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Success",
		Data:    healthData,
	})
}

// Ready handles readiness check endpoint
// @Summary Readiness Check
// @Description Returns readiness status of the API
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} dto.SuccessResponse
// @Router /readyz [get]
func (h *Handler) Ready(c *gin.Context) {
	// TODO: Add actual readiness checks (database, cache, etc.)
	readinessData := gin.H{
		"ready": true,
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Ready",
		Data:    readinessData,
	})
}

// Info returns API information
// @Summary API Information
// @Description Returns API metadata and information
// @Tags info
// @Accept json
// @Produce json
// @Success 200 {object} dto.SuccessResponse
// @Router /api/v1/info [get]
func (h *Handler) Info(c *gin.Context) {
	infoData := gin.H{
		"name":        h.config.App.Name,
		"version":     h.config.App.Version,
		"environment": h.config.App.Env,
		"api_version": "v1",
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Info",
		Data:    infoData,
	})
}

// NotFoundHandler handles 404 errors
func NotFoundHandler(c *gin.Context) {
	c.JSON(http.StatusNotFound, dto.ErrorResponse{
		Error:   "Not Found",
		Message: "The requested resource was not found",
	})
}

// MethodNotAllowedHandler handles 405 errors
func MethodNotAllowedHandler(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, dto.ErrorResponse{
		Error:   "Method Not Allowed",
		Message: "The HTTP method is not allowed for this resource",
	})
}
