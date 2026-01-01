package handler

import (
	"net/http"
	"strings"

	ccxt "github.com/ccxt/ccxt/go/v4"
	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
)

// ExchangeHandler holds exchange related handlers
type ExchangeHandler struct {
	// no state for now
}

// RegisterRoutes registers exchange routes on the provided router group
func (h *ExchangeHandler) RegisterRoutes(rg *gin.RouterGroup) {
	grp := rg.Group("/exchange")
	grp.GET("/:name/symbols", h.GetSymbols)
}

// GetSymbols returns symbols for the named exchange using ccxt go bindings
func (h *ExchangeHandler) GetSymbols(c *gin.Context) {
	name := strings.ToLower(c.Param("name"))
	if name == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "exchange_name_required",
			Message: "Exchange name required",
		})
		return
	}

	ex, ok := ccxt.DynamicallyCreateInstance(name, make(map[string]interface{}))
	if !ok {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "unsupported_exchange",
			Message: "Unsupported exchange: " + name,
		})
		return
	}

	result := <-ex.LoadMarkets()
	if err, ok := result.(error); ok {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "exchange_load_failed",
			Message: err.Error(),
		})
		return
	}

	symbols := ex.GetSymbols()
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "[" + strings.ToUpper(name) + "] Symbols loaded",
		Data: map[string]interface{}{
			"exchange": name,
			"symbols":  symbols,
		},
	})
}
