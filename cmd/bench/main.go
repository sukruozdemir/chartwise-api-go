package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/sukruozdemir/chartwise-api-go/internal/config"
	"github.com/sukruozdemir/chartwise-api-go/internal/services"
	"github.com/sukruozdemir/chartwise-api-go/pkg/logger"
)

func main() {
	exchange := flag.String("exchange", "binance", "exchange id (e.g., binance)")
	symbol := flag.String("symbol", "BTC/USDT", "market symbol (e.g., BTC/USDT)")
	timeframe := flag.String("timeframe", "1h", "candle timeframe (e.g., 1h)")
	count := flag.Int("count", 1000, "number of candles to fetch")
	maxWorkers := flag.Int("max_workers", 0, "override max workers (0 to use config)")
	flag.Parse()

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		return
	}

	appLogger := logger.NewLoggerWithLevel(cfg.Log.Level, cfg.Log.Format)
	defer appLogger.Sync()

	svc := services.NewExchangeService(appLogger, cfg)

	// if user provided override, set it in cfg
	if *maxWorkers > 0 {
		cfg.OHLCV.MaxWorkers = *maxWorkers
	}

	symbolMap := services.MarketSymbol{
		"symbol": *symbol,
	}

	start := time.Now()
	data, err := svc.FetchDataWithLookback(*exchange, symbolMap, *timeframe, *count)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("error fetching data: %v\n", err)
		return
	}

	fmt.Printf("Fetched %d candles in %s (exchange=%s symbol=%s timeframe=%s workers=%d)\n", len(data), elapsed, *exchange, *symbol, *timeframe, cfg.OHLCV.MaxWorkers)
}
