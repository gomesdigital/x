package prices

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// PriceData holds price information for an asset
type PriceData struct {
	Symbol    string
	Price     float64
	Change24h float64
	UpdatedAt time.Time
}

// PriceFetcher fetches real-time prices for crypto and stocks
type PriceFetcher struct {
	cache       map[string]*PriceData
	mu          sync.RWMutex
	client      *http.Client
	stopChan    chan struct{}
	updateCB    func()
	interval    time.Duration
	isConnected bool
	lastError   string
}

// NewPriceFetcher creates a new price fetcher
func NewPriceFetcher(updateInterval time.Duration, updateCallback func()) *PriceFetcher {
	return &PriceFetcher{
		cache:    make(map[string]*PriceData),
		client:   &http.Client{Timeout: 10 * time.Second},
		stopChan: make(chan struct{}),
		updateCB: updateCallback,
		interval: updateInterval,
	}
}

// CoinGeckoResponse represents the API response from CoinGecko
type CoinGeckoResponse map[string]struct {
	USD          float64 `json:"usd"`
	USD24hChange float64 `json:"usd_24h_change"`
}

// GetPrice returns the cached price for a symbol
func (pf *PriceFetcher) GetPrice(symbol string) (*PriceData, bool) {
	pf.mu.RLock()
	defer pf.mu.RUnlock()
	data, ok := pf.cache[strings.ToUpper(symbol)]
	return data, ok
}

// FetchCryptoPrices fetches cryptocurrency prices from CoinGecko API
func (pf *PriceFetcher) FetchCryptoPrices(symbols []string) error {
	if len(symbols) == 0 {
		return nil
	}

	// Map common symbols to CoinGecko IDs
	symbolToID := map[string]string{
		"BTC":   "bitcoin",
		"ETH":   "ethereum",
		"SOL":   "solana",
		"ADA":   "cardano",
		"DOT":   "polkadot",
		"DOGE":  "dogecoin",
		"XRP":   "ripple",
		"AVAX":  "avalanche-2",
		"MATIC": "matic-network",
		"LINK":  "chainlink",
	}

	var ids []string
	symbolMap := make(map[string]string) // id -> symbol
	for _, sym := range symbols {
		sym = strings.ToUpper(sym)
		if id, ok := symbolToID[sym]; ok {
			ids = append(ids, id)
			symbolMap[id] = sym
		}
	}

	if len(ids) == 0 {
		return nil
	}

	url := fmt.Sprintf(
		"https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd&include_24hr_change=true",
		strings.Join(ids, ","),
	)

	resp, err := pf.client.Get(url)
	if err != nil {
		pf.mu.Lock()
		pf.isConnected = false
		pf.lastError = "Network error: " + err.Error()
		pf.mu.Unlock()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		pf.mu.Lock()
		pf.isConnected = false
		pf.lastError = fmt.Sprintf("API error: HTTP %d", resp.StatusCode)
		pf.mu.Unlock()
		return fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result CoinGeckoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		pf.mu.Lock()
		pf.isConnected = false
		pf.lastError = "Failed to parse response"
		pf.mu.Unlock()
		return err
	}

	pf.mu.Lock()
	pf.isConnected = true
	pf.lastError = ""
	for id, data := range result {
		if symbol, ok := symbolMap[id]; ok {
			pf.cache[symbol] = &PriceData{
				Symbol:    symbol,
				Price:     data.USD,
				Change24h: data.USD24hChange,
				UpdatedAt: time.Now(),
			}
		}
	}
	pf.mu.Unlock()

	return nil
}

// FetchStockPrices fetches stock prices
// Note: Real stock price APIs require paid subscriptions (Alpha Vantage, Polygon.io, etc.)
// This implementation is a placeholder - integrate with your preferred stock API
func (pf *PriceFetcher) FetchStockPrices(symbols []string) error {
	// TODO: Integrate with a real stock price API
	// For now, stock prices must be manually updated in the config's current_balance field
	// or integrate with: Alpha Vantage, Yahoo Finance, Polygon.io, IEX Cloud, etc.
	return nil
}

// StartAutoUpdate starts automatic price updates
func (pf *PriceFetcher) StartAutoUpdate(cryptoSymbols, stockSymbols []string) {
	go func() {
		ticker := time.NewTicker(pf.interval)
		defer ticker.Stop()

		// Initial fetch
		pf.FetchCryptoPrices(cryptoSymbols)
		pf.FetchStockPrices(stockSymbols)
		if pf.updateCB != nil {
			pf.updateCB()
		}

		for {
			select {
			case <-ticker.C:
				pf.FetchCryptoPrices(cryptoSymbols)
				pf.FetchStockPrices(stockSymbols)
				if pf.updateCB != nil {
					pf.updateCB()
				}
			case <-pf.stopChan:
				return
			}
		}
	}()
}

// Stop stops the auto-update goroutine
func (pf *PriceFetcher) Stop() {
	close(pf.stopChan)
}

// GetAllPrices returns all cached prices
func (pf *PriceFetcher) GetAllPrices() map[string]*PriceData {
	pf.mu.RLock()
	defer pf.mu.RUnlock()

	result := make(map[string]*PriceData)
	for k, v := range pf.cache {
		result[k] = v
	}
	return result
}

// IsConnected returns whether the last API call was successful
func (pf *PriceFetcher) IsConnected() bool {
	pf.mu.RLock()
	defer pf.mu.RUnlock()
	return pf.isConnected
}

// GetLastError returns the last error message
func (pf *PriceFetcher) GetLastError() string {
	pf.mu.RLock()
	defer pf.mu.RUnlock()
	return pf.lastError
}
