package handler

import (
	"net/http"
	"strings"

	ccxt "github.com/ccxt/ccxt/go/v4"
	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
	"github.com/sukruozdemir/chartwise-api-go/pkg/errors"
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
		c.Error(errors.BadRequest("exchange name is required"))
		return
	}

	ex, ok := ccxt.DynamicallyCreateInstance(name, make(map[string]any))
	if !ok {
		c.Error(errors.BadRequest("invalid exchange: " + name))
		return
	}

	markets := <-ex.LoadMarkets()
	if err, ok := markets.(error); ok {
		c.Error(errors.CCXTError(err))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "symbols loaded",
		Data: map[string]any{
			"exchange": name,
			"symbols":  markets,
		},
	})
}
