package prices

import (
	"testing"
	"time"
)

func TestNewPriceFetcher(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)
	if pf == nil {
		t.Fatal("NewPriceFetcher should not return nil")
	}
	if pf.cache == nil {
		t.Error("cache should be initialized")
	}
	if pf.client == nil {
		t.Error("client should be initialized")
	}
}

func TestGetPriceNotFound(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)

	_, ok := pf.GetPrice("NONEXISTENT")
	if ok {
		t.Error("GetPrice should return false for non-existent symbol")
	}
}

func TestFetchStockPrices(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)

	// Stock prices are not simulated, so this should just not error
	symbols := []string{"AAPL", "MSFT", "GOOGL"}
	err := pf.FetchStockPrices(symbols)
	if err != nil {
		t.Fatalf("FetchStockPrices failed: %v", err)
	}
}

func TestGetAllPrices(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)

	// Initially empty
	allPrices := pf.GetAllPrices()
	if len(allPrices) != 0 {
		t.Errorf("Expected 0 prices initially, got %d", len(allPrices))
	}

	// Verify it's a copy
	allPrices["TEST"] = &PriceData{Symbol: "TEST"}
	if _, ok := pf.GetPrice("TEST"); ok {
		t.Error("GetAllPrices should return a copy, not the original map")
	}
}

func TestEmptySymbolsList(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)

	// Should not panic with empty lists
	err := pf.FetchCryptoPrices(nil)
	if err != nil {
		t.Error("FetchCryptoPrices should handle nil without error")
	}

	err = pf.FetchCryptoPrices([]string{})
	if err != nil {
		t.Error("FetchCryptoPrices should handle empty slice without error")
	}

	err = pf.FetchStockPrices(nil)
	if err != nil {
		t.Error("FetchStockPrices should handle nil")
	}
}

func TestConnectionStatus(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)

	// Initially not connected (no successful fetch yet)
	if pf.IsConnected() {
		t.Error("Should not be connected initially")
	}

	// After a failed fetch (no network), should still not be connected
	pf.FetchCryptoPrices([]string{"BTC"})
	if pf.IsConnected() {
		t.Error("Should not be connected after failed fetch")
	}

	// Should have an error message
	if pf.GetLastError() == "" {
		t.Error("Should have error message after failed fetch")
	}
}

func TestUpdateCallback(t *testing.T) {
	callbackChan := make(chan struct{}, 10)
	pf := NewPriceFetcher(1*time.Second, func() {
		select {
		case callbackChan <- struct{}{}:
		default:
		}
	})

	// Start auto update with some symbols
	pf.StartAutoUpdate([]string{"BTC"}, []string{"AAPL"})
	defer pf.Stop()

	// Wait for initial callback (happens immediately on start)
	select {
	case <-callbackChan:
		// Success - callback was called
	case <-time.After(2 * time.Second):
		t.Error("Update callback should have been called")
	}
}

func TestCachePersistsOnError(t *testing.T) {
	pf := NewPriceFetcher(10*time.Second, nil)

	// Manually add a price to cache
	pf.mu.Lock()
	pf.cache["BTC"] = &PriceData{
		Symbol:    "BTC",
		Price:     50000.0,
		Change24h: 2.5,
		UpdatedAt: time.Now(),
	}
	pf.mu.Unlock()

	// Try to fetch (will fail without network)
	pf.FetchCryptoPrices([]string{"BTC"})

	// Cache should still have the old value
	price, ok := pf.GetPrice("BTC")
	if !ok {
		t.Error("Cached price should persist after failed fetch")
	}
	if price.Price != 50000.0 {
		t.Errorf("Cached price should be 50000.0, got %f", price.Price)
	}
}
