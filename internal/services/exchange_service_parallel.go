package services

import (
	"sort"
	"sync"
	"time"

	ccxt "github.com/ccxt/ccxt/go/v4"
	"github.com/sukruozdemir/chartwise-api-go/pkg/errors"
)

// FetchDataWithLookbackParallel fetches historical OHLCV data using parallel requests
// This is an alternative implementation that can be 3-5x faster than sequential fetching
// Use this when fetching large amounts of historical data (500+ candles)
func (s *exchangeService) FetchDataWithLookbackParallel(exchangeName string, symbol MarketSymbol, timeframe string, requestedDataCount int) ([][]interface{}, error) {
	// Validate inputs (same as sequential version)
	if exchangeName == "" {
		return nil, errors.BadRequest("exchange name is required")
	}
	if len(symbol) == 0 {
		return nil, errors.BadRequest("symbol is required")
	}
	if timeframe == "" {
		return nil, errors.BadRequest("timeframe is required")
	}
	if requestedDataCount <= 0 {
		return nil, errors.BadRequest("requested data count must be positive")
	}

	// Initialize exchange instance
	exchangeRaw, ok := ccxt.DynamicallyCreateInstance(exchangeName, make(map[string]any))
	if !ok {
		return nil, errors.BadRequest("invalid exchange: " + exchangeName)
	}
	exchangeRaw.LoadMarkets()

	// Extract symbol string
	symbolID, ok := symbol["symbol"].(string)
	if !ok {
		return nil, errors.BadRequest("invalid symbol format")
	}

	// Parse timeframe to milliseconds
	timeframeSecs := exchangeRaw.ParseTimeframe(timeframe)
	if timeframeSecs == nil {
		return nil, errors.BadRequest("invalid timeframe: " + timeframe)
	}
	timeframeSecsInt, ok := timeframeSecs.(int)
	if !ok {
		return nil, errors.BadRequest("invalid timeframe: " + timeframe)
	}
	timeframeMs := int64(timeframeSecsInt) * 1000

	// Calculate time ranges for parallel fetching
	nowMs := time.Now().UnixMilli()
	startDate := nowMs - int64(requestedDataCount)*timeframeMs
	endDate := nowMs

	limit := s.config.OHLCV.DefaultLimit
	if limit < 1000 {
		limit = 1000
	}

	// Calculate batch ranges
	type batchRange struct {
		start int64
		end   int64
		index int
	}
	var batches []batchRange
	currentStart := startDate
	batchIndex := 0
	for currentStart < endDate {
		batchEnd := currentStart + int64(limit)*timeframeMs
		if batchEnd > endDate {
			batchEnd = endDate
		}
		batches = append(batches, batchRange{
			start: currentStart,
			end:   batchEnd,
			index: batchIndex,
		})
		currentStart = batchEnd
		batchIndex++
	}

	s.logger.Infof("Fetching %d %s candles for %s in %d parallel batches", requestedDataCount, timeframe, symbolID, len(batches))

	// Fetch batches in parallel with controlled concurrency
	// Determine max workers from config with safe bounds
	maxWorkers := s.config.OHLCV.MaxWorkers
	if maxWorkers <= 0 {
		maxWorkers = 1
	}
	if maxWorkers > 50 {
		maxWorkers = 50 // hard cap to avoid runaway concurrency
	}
	if len(batches) < maxWorkers {
		maxWorkers = len(batches)
	}

	type batchResult struct {
		index int
		data  [][]interface{}
		err   error
	}

	resultChan := make(chan batchResult, len(batches))
	semaphore := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	// Launch workers
	for _, batch := range batches {
		wg.Add(1)
		go func(b batchRange) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire semaphore
			defer func() { <-semaphore }() // Release semaphore

			// Fetch data for this batch
			result := <-exchangeRaw.FetchOHLCV(symbolID, timeframe, b.start, limit)

			if ccxt.IsError(result) {
				err := ccxt.CreateReturnError(result)
				s.logger.Warnf("Error fetching batch %d: %v", b.index, err)
				resultChan <- batchResult{index: b.index, data: nil, err: err}
				return
			}

			ohlcvArray := ccxt.NewOHLCVArray(result)
			batchData := make([][]interface{}, 0, len(ohlcvArray))
			for _, candle := range ohlcvArray {
				batchData = append(batchData, []interface{}{
					float64(candle.Timestamp),
					candle.Open,
					candle.High,
					candle.Low,
					candle.Close,
					candle.Volume,
				})
			}

			resultChan <- batchResult{index: b.index, data: batchData, err: nil}
		}(batch)

		// Add small delay between goroutine launches to avoid burst
		time.Sleep(50 * time.Millisecond)
	}

	// Wait for all workers to complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect and order results
	results := make(map[int][][]interface{})
	for result := range resultChan {
		if result.err == nil && result.data != nil {
			results[result.index] = result.data
		}
	}

	// Merge results in order
	var allData [][]interface{}
	for i := 0; i < len(batches); i++ {
		if batchData, exists := results[i]; exists {
			allData = append(allData, batchData...)
		}
	}

	// Sort by timestamp to ensure correct order
	sort.Slice(allData, func(i, j int) bool {
		ti, _ := allData[i][0].(float64)
		tj, _ := allData[j][0].(float64)
		return ti < tj
	})

	s.logger.Infof("Successfully fetched %d total candles for %s (parallel mode)", len(allData), symbolID)
	return allData, nil
}
