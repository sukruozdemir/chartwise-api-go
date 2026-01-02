package handler

import (
	"fmt"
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
	grp.GET("/:exchange/symbols", h.GetSymbols)
	grp.GET("/:exchange/ohlcv", h.FetchOHLCV)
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
// @Param exchange path string true "Exchange name (e.g., binance, coinbase)"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/exchange/{name}/symbols [get]
func (h *ExchangeHandler) GetSymbols(c *gin.Context) {
	// Extract and normalize exchange name
	exchangeName := strings.ToLower(strings.TrimSpace(c.Param("exchange")))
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

// FetchOHLCV fetches historical OHLCV candle data with specified lookback period
// Query parameters:
//   - symbol: required, base symbol (e.g., 'BTC', 'ETH')
//   - market_type: optional, market type 'spot' or 'swap' (default: 'spot')
//   - timeframe: required, candle timeframe (e.g., '1h', '1d')
//   - data_count: required, number of candles to fetch (1-5000)
//
// @Summary Fetch OHLCV Data
// @Description Fetches historical candlestick data with lookback period
// @Tags exchange
// @Accept json
// @Produce json
// @Param exchange path string true "Exchange name (e.g., binance)"
// @Param symbol query string true "Base symbol (e.g., BTC, ETH)"
// @Param market_type query string false "Market type" Enums(spot,swap) default(spot)
// @Param timeframe query string true "Candle timeframe" Enums(1m,5m,15m,30m,1h,4h,1d,1w,1M)
// @Param data_count query int true "Number of candles to fetch (1-5000)"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/exchange/{exchange}/fetch_ohlcv [get]
func (h *ExchangeHandler) FetchOHLCV(c *gin.Context) {
	// Extract and normalize exchange name
	exchangeName := strings.ToLower(strings.TrimSpace(c.Param("exchange")))
	if exchangeName == "" {
		c.Error(errors.BadRequest("exchange name is required"))
		return
	}

	// Extract and validate symbol (base symbol like 'BTC', 'ETH')
	baseSymbol := strings.ToUpper(strings.TrimSpace(c.Query("symbol")))
	if baseSymbol == "" {
		c.Error(errors.BadRequest("symbol is required"))
		return
	}

	// Extract market type (default: 'spot')
	marketType := strings.ToLower(strings.TrimSpace(c.DefaultQuery("market_type", "spot")))
	if marketType != "spot" && marketType != "swap" {
		c.Error(errors.BadRequest("market_type must be 'spot' or 'swap'"))
		return
	}

	// Extract and validate timeframe
	timeframe := strings.ToLower(strings.TrimSpace(c.Query("timeframe")))
	if timeframe == "" {
		c.Error(errors.BadRequest("timeframe is required"))
		return
	}

	// Parse requested data count
	var dataCount int
	if countStr := c.Query("data_count"); countStr == "" {
		c.Error(errors.BadRequest("data_count is required"))
		return
	} else if _, err := fmt.Sscanf(countStr, "%d", &dataCount); err != nil || dataCount <= 0 || dataCount > 5000 {
		c.Error(errors.BadRequest("data_count must be a positive integer between 1 and 5000"))
		return
	}

	// Build full symbol by appending /USDT
	fullSymbol := baseSymbol + "/USDT"

	// Create symbol map
	symbolMap := services.MarketSymbol{
		"symbol": fullSymbol,
		"type":   marketType,
	}

	// Call service layer
	ohlcvData, err := h.exchangeService.FetchDataWithLookback(exchangeName, symbolMap, timeframe, dataCount)
	if err != nil {
		c.Error(err)
		return
	}

	// Convert to OHLCVDataPoints for response
	dataPoints := make([]dto.OHLCVDataPoint, len(ohlcvData))
	for i, candle := range ohlcvData {
		if len(candle) >= 6 {
			dataPoints[i] = dto.OHLCVDataPoint{
				candle[0], candle[1], candle[2], candle[3], candle[4], candle[5],
			}
		}
	}

	// Return success response
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "OHLCV data fetched successfully",
		Data: dto.FetchOHLCVResponse{
			Exchange:   exchangeName,
			Symbol:     fullSymbol,
			Timeframe:  timeframe,
			DataPoints: dataPoints,
			Total:      len(dataPoints),
		},
	})
}
