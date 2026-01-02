package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
	"github.com/sukruozdemir/chartwise-api-go/internal/services"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	logger        *logger.Logger
	healthService services.HealthService
}

// NewHandler creates a new handler instance
func NewHandler(log *logger.Logger, healthSvc services.HealthService) *Handler {
	return &Handler{
		logger:        log,
		healthService: healthSvc,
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
	healthStatus := h.healthService.GetHealthStatus()

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Service is healthy",
		Data:    healthStatus,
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
	readinessStatus := h.healthService.GetReadinessStatus()

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Service is ready",
		Data:    readinessStatus,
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
	apiInfo := h.healthService.GetAPIInfo()

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "API Information",
		Data:    apiInfo,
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
