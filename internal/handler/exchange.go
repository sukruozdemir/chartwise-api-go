package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
	"github.com/sukruozdemir/chartwise-api-go/internal/services"
	"github.com/sukruozdemir/chartwise-api-go/pkg/errors"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

// ExchangeHandler holds exchange related handlers
type ExchangeHandler struct {
	logger          *logger.Logger
	exchangeService services.ExchangeService
}

// NewExchangeHandler creates a new ExchangeHandler with logger and exchange service
func NewExchangeHandler(log *logger.Logger, exchangeSvc services.ExchangeService) *ExchangeHandler {
	return &ExchangeHandler{
		logger:          log,
		exchangeService: exchangeSvc,
	}
}

// RegisterRoutes registers exchange routes on the provided router group
func (h *ExchangeHandler) RegisterRoutes(rg *gin.RouterGroup) {
	grp := rg.Group("/exchange")
	grp.GET("", h.GetAvailableExchanges)
	grp.GET("/:name/symbols", h.GetSymbols)
}

// GetAvailableExchanges returns a list of all supported exchanges from CCXT
//
// @Summary Get Available Exchanges
// @Description Retrieves list of all supported cryptocurrency exchanges
// @Tags exchange
// @Accept json
// @Produce json
// @Success 200 {object} dto.SuccessResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/exchange [get]
func (h *ExchangeHandler) GetAvailableExchanges(c *gin.Context) {
	// Call service layer
	result, err := h.exchangeService.GetAvailableExchanges()
	if err != nil {
		c.Error(err)
		return
	}

	// Return success response
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "exchanges loaded successfully",
		Data:    result,
	})
}

// GetSymbols returns symbols for the named exchange using ccxt go bindings with caching
// Query parameters:
//   - type: optional, "spot" or "swap" to filter by type
//   - shortList: optional, "true" to return minimal data (id, base, quote, type, active)
//
// @Summary Get Exchange Symbols
// @Description Retrieves trading symbols for a specific exchange
// @Tags exchange
// @Accept json
// @Produce json
// @Param name path string true "Exchange name (e.g., binance, coinbase)"
// @Param type query string false "Market type filter" Enums(spot, swap)
// @Param shortList query bool false "Return minimal data"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/exchange/{name}/symbols [get]
func (h *ExchangeHandler) GetSymbols(c *gin.Context) {
	// Extract and normalize exchange name
	exchangeName := strings.ToLower(strings.TrimSpace(c.Param("name")))
	if exchangeName == "" {
		c.Error(errors.BadRequest("exchange name is required"))
		return
	}

	// Extract query parameters
	filterType := strings.ToLower(c.DefaultQuery("type", ""))
	shortList := c.DefaultQuery("shortList", "false") == "true"

	// Call service layer
	result, err := h.exchangeService.GetSymbols(exchangeName, filterType, shortList)
	if err != nil {
		c.Error(err)
		return
	}

	// Return success response
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "symbols loaded successfully",
		Data:    result,
	})
}
