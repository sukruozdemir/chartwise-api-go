package services

import (
	"sort"
	"sync"
	"time"

	ccxt "github.com/ccxt/ccxt/go/v4"
	"github.com/sukruozdemir/chartwise-api-go/internal/config"
	"github.com/sukruozdemir/chartwise-api-go/pkg/errors"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

// ExchangeService defines the interface for exchange operations
type ExchangeService interface {
	GetSymbols(exchangeName, filterType string, shortList bool) (*ExchangeSymbolsResult, error)
	GetAvailableExchanges() (*AvailableExchangesResult, error)
	ClearCache(exchangeName string)
	FetchDataWithLookback(exchangeName string, symbol MarketSymbol, timeframe string, requestedDataCount int) ([][]any, error)
}

// ExchangeSymbolsResult represents the result of getting symbols
type ExchangeSymbolsResult struct {
	Exchange string         `json:"exchange"`
	Spot     []MarketSymbol `json:"spot"`
	Swap     []MarketSymbol `json:"swap"`
}

// AvailableExchangesResult represents the result of getting available exchanges
type AvailableExchangesResult struct {
	Exchanges []Exchange `json:"exchanges"`
	Total     int        `json:"total"`
}

// Exchange represents a single exchange with basic info
type Exchange struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country,omitempty"`
	URL     string `json:"url,omitempty"`
}

// MarketSymbol represents a single market symbol
type MarketSymbol map[string]any

// cachedMarkets holds markets data with expiry
type cachedMarkets struct {
	data      *sync.Map
	expiresAt time.Time
}

type exchangeService struct {
	logger       *logger.Logger
	config       *config.Config
	marketsCache sync.Map // map[string]*cachedMarkets
}

// NewExchangeService creates a new exchange service instance
func NewExchangeService(log *logger.Logger, cfg *config.Config) ExchangeService {
	return &exchangeService{
		logger: log,
		config: cfg,
	}
}

// GetAvailableExchanges retrieves a list of all available exchanges from CCXT
func (s *exchangeService) GetAvailableExchanges() (*AvailableExchangesResult, error) {
	s.logger.Debug("Fetching list of available exchanges")

	exchanges := ccxt.Exchanges
	if len(exchanges) == 0 {
		return nil, errors.InternalServer("no exchanges available from CCXT")
	}

	// Convert to result structure with sorting
	exchangeList := make([]Exchange, 0, len(exchanges))
	for _, id := range exchanges {
		exchangeList = append(exchangeList, Exchange{
			ID:   id,
			Name: id,
		})
	}

	// Sort alphabetically by ID
	s.sortExchangesByID(exchangeList)

	s.logger.Infof("Retrieved %d available exchanges", len(exchangeList))

	return &AvailableExchangesResult{
		Exchanges: exchangeList,
		Total:     len(exchangeList),
	}, nil
}

// GetSymbols retrieves symbols for a given exchange with optional filtering
func (s *exchangeService) GetSymbols(exchangeName, filterType string, shortList bool) (*ExchangeSymbolsResult, error) {
	// Validate exchange name
	if exchangeName == "" {
		return nil, errors.BadRequest("exchange name is required")
	}

	// Validate type parameter
	if err := s.validateTypeParam(filterType); err != nil {
		return nil, err
	}

	// Get markets with caching
	markets, err := s.getMarketsWithCache(exchangeName)
	if err != nil {
		return nil, err
	}

	// Process and filter markets
	spotList, swapList := s.processMarkets(markets, filterType, shortList)

	// Sort by base currency for stable output
	s.sortMarketsByBase(spotList)
	s.sortMarketsByBase(swapList)

	return &ExchangeSymbolsResult{
		Exchange: exchangeName,
		Spot:     spotList,
		Swap:     swapList,
	}, nil
}

// ClearCache clears the cache for a specific exchange or all if empty
func (s *exchangeService) ClearCache(exchangeName string) {
	if exchangeName != "" {
		s.marketsCache.Delete(exchangeName)
		s.logger.Infof("Cache cleared for exchange: %s", exchangeName)
	} else {
		s.marketsCache = sync.Map{}
		s.logger.Info("All exchange caches cleared")
	}
}

// validateTypeParam validates the type query parameter
func (s *exchangeService) validateTypeParam(filterType string) error {
	if filterType != "" && filterType != "spot" && filterType != "swap" {
		return errors.BadRequest("type must be 'spot' or 'swap'")
	}
	return nil
}

// getMarketsWithCache retrieves markets from cache or fetches them
func (s *exchangeService) getMarketsWithCache(name string) (*sync.Map, error) {
	// Check cache first if enabled
	if s.config.Cache.Enabled {
		if cached, ok := s.marketsCache.Load(name); ok {
			cm := cached.(*cachedMarkets)
			if time.Now().Before(cm.expiresAt) {
				s.logger.Debugf("Cache hit for exchange: %s", name)
				return cm.data, nil
			}
			s.logger.Debugf("Cache expired for exchange: %s", name)
		}
	}

	// Fetch fresh data
	s.logger.Debugf("Fetching markets for exchange: %s", name)
	exchange, ok := ccxt.DynamicallyCreateInstance(name, make(map[string]any))
	if !ok {
		return nil, errors.BadRequest("invalid exchange: " + name)
	}

	exchange.LoadMarkets()
	markets := exchange.GetMarkets()

	// Cache the markets if cache is enabled
	if s.config.Cache.Enabled {
		s.marketsCache.Store(name, &cachedMarkets{
			data:      markets,
			expiresAt: time.Now().Add(s.config.Cache.TTL),
		})
		s.logger.Debugf("Cached markets for exchange: %s (TTL: %v)", name, s.config.Cache.TTL)
	}

	return markets, nil
}

// processMarkets filters and transforms market data
func (s *exchangeService) processMarkets(markets *sync.Map, filterType string, shortList bool) ([]MarketSymbol, []MarketSymbol) {
	spotList := make([]MarketSymbol, 0, 100)
	swapList := make([]MarketSymbol, 0, 100)

	markets.Range(func(key, value any) bool {
		symbol, ok := key.(string)
		if !ok {
			return true
		}

		marketMap, ok := value.(map[string]any)
		if !ok {
			return true
		}

		// Apply filters (USDT quote, active status, valid type)
		if !s.shouldIncludeMarket(marketMap, filterType) {
			return true
		}

		// Build market entry based on shortList flag
		entry := s.buildMarketEntry(symbol, marketMap, shortList)

		// Categorize by type
		typ, _ := marketMap["type"].(string)
		switch typ {
		case "spot":
			spotList = append(spotList, entry)
		case "swap":
			swapList = append(swapList, entry)
		}

		return true
	})

	return spotList, swapList
}

// shouldIncludeMarket checks if a market passes all filters
func (s *exchangeService) shouldIncludeMarket(marketMap map[string]any, filterType string) bool {
	// Check quote currency - only USDT pairs
	quote, _ := marketMap["quote"].(string)
	if quote != "USDT" {
		return false
	}

	// Check active status
	active, _ := marketMap["active"].(bool)
	if !active {
		return false
	}

	// Check and filter by type
	typ, ok := marketMap["type"].(string)
	if !ok || (typ != "spot" && typ != "swap") {
		return false
	}

	// Apply type filter if specified
	if filterType != "" && typ != filterType {
		return false
	}

	return true
}

// buildMarketEntry constructs a market entry based on shortList flag
func (s *exchangeService) buildMarketEntry(symbol string, marketMap map[string]any, shortList bool) MarketSymbol {
	if shortList {
		return MarketSymbol{
			"id":     marketMap["id"],
			"symbol": symbol,
			"base":   marketMap["base"],
			"quote":  marketMap["quote"],
			"type":   marketMap["type"],
			"active": marketMap["active"],
		}
	}

	// Full market data
	entry := make(MarketSymbol, len(marketMap)+1)
	for k, v := range marketMap {
		entry[k] = v
	}
	entry["symbol"] = symbol
	return entry
}

// sortMarketsByBase sorts markets alphabetically by base currency
func (s *exchangeService) sortMarketsByBase(markets []MarketSymbol) {
	sort.SliceStable(markets, func(i, j int) bool {
		bi, _ := markets[i]["base"].(string)
		bj, _ := markets[j]["base"].(string)
		return bi < bj
	})
}

// sortExchangesByID sorts exchanges alphabetically by ID
func (s *exchangeService) sortExchangesByID(exchanges []Exchange) {
	sort.SliceStable(exchanges, func(i, j int) bool {
		return exchanges[i].ID < exchanges[j].ID
	})
}

// FetchDataWithLookback fetches historical OHLCV data with specified lookback period
func (s *exchangeService) FetchDataWithLookback(exchangeName string, symbol MarketSymbol, timeframe string, requestedDataCount int) ([][]interface{}, error) {
	// Delegate to parallel implementation for better performance
	return s.FetchDataWithLookbackParallel(exchangeName, symbol, timeframe, requestedDataCount)
}
