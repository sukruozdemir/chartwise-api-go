package dto

// AvailableExchangesRequest represents the request parameters for getting available exchanges
type AvailableExchangesRequest struct {
}

// AvailableExchangesResponse represents the response for available exchanges
type AvailableExchangesResponse struct {
	Exchanges []ExchangeInfo `json:"exchanges"`
	Total     int            `json:"total"`
}

// ExchangeInfo represents a single exchange
type ExchangeInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country,omitempty"`
	URL     string `json:"url,omitempty"`
}

// ExchangeSymbolsRequest represents the request parameters for getting exchange symbols
type ExchangeSymbolsRequest struct {
	ExchangeName string `uri:"name" binding:"required"`
	Type         string `form:"type" binding:"omitempty,oneof=spot swap"`
	ShortList    bool   `form:"shortList"`
}

// ExchangeSymbolsResponse represents the response for exchange symbols
type ExchangeSymbolsResponse struct {
	Exchange string                   `json:"exchange"`
	Spot     []map[string]interface{} `json:"spot"`
	Swap     []map[string]interface{} `json:"swap"`
}

// HealthCheckResponse represents health check response
type HealthCheckResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Env     string `json:"env"`
	Name    string `json:"name"`
}

// ReadinessCheckResponse represents readiness check response
type ReadinessCheckResponse struct {
	Ready            bool `json:"ready"`
	DatabaseReady    bool `json:"database_ready,omitempty"`
	CacheReady       bool `json:"cache_ready,omitempty"`
	ExternalServices bool `json:"external_services_ready,omitempty"`
}

// OHLCVDataPoint represents a single OHLCV candle [timestamp, open, high, low, close, volume]
type OHLCVDataPoint [6]any

// FetchOHLCVRequest represents the request parameters for fetching OHLCV data
type FetchOHLCVRequest struct {
	ExchangeName       string `uri:"exchange" binding:"required"`
	Symbol             string `form:"symbol" binding:"required"`
	Timeframe          string `form:"timeframe" binding:"required,oneof=1m 5m 15m 30m 1h 4h 1d 1w 1M"`
	RequestedDataCount int    `form:"count" binding:"required,min=1,max=5000"`
}

// FetchOHLCVResponse represents the response for OHLCV data
type FetchOHLCVResponse struct {
	Exchange   string           `json:"exchange"`
	Symbol     string           `json:"symbol"`
	Timeframe  string           `json:"timeframe"`
	DataPoints []OHLCVDataPoint `json:"data_points"`
	Total      int              `json:"total"`
}

// APIInfoResponse represents API info response
type APIInfoResponse struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Env        string `json:"environment"`
	APIVersion string `json:"api_version"`
}
