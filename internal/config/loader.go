package config

import (
	"os"
	"sync"

	"financial-dashboard/internal/models"

	"github.com/BurntSushi/toml"
)

// ConfigLoader handles loading and hot-reloading of configuration
type ConfigLoader struct {
	configPath string
	portfolio  *models.PortfolioConfig
	mu         sync.RWMutex
	listeners  []func(*models.PortfolioConfig)
}

// NewConfigLoader creates a new configuration loader
func NewConfigLoader(configPath string) *ConfigLoader {
	return &ConfigLoader{
		configPath: configPath,
		portfolio:  &models.PortfolioConfig{},
		listeners:  make([]func(*models.PortfolioConfig), 0),
	}
}

// Load loads the configuration from the TOML file
func (cl *ConfigLoader) Load() error {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	data, err := os.ReadFile(cl.configPath)
	if err != nil {
		return err
	}

	var portfolio models.PortfolioConfig
	if _, err := toml.Decode(string(data), &portfolio); err != nil {
		return err
	}

	cl.portfolio = &portfolio
	return nil
}

// Reload reloads the configuration and notifies listeners
func (cl *ConfigLoader) Reload() error {
	if err := cl.Load(); err != nil {
		return err
	}

	cl.mu.RLock()
	portfolio := cl.portfolio
	listeners := cl.listeners
	cl.mu.RUnlock()

	for _, listener := range listeners {
		listener(portfolio)
	}

	return nil
}

// GetPortfolio returns the current portfolio configuration
func (cl *ConfigLoader) GetPortfolio() *models.PortfolioConfig {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.portfolio
}

// OnChange registers a listener for configuration changes
func (cl *ConfigLoader) OnChange(listener func(*models.PortfolioConfig)) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	cl.listeners = append(cl.listeners, listener)
}

// GetConfigPath returns the configuration file path
func (cl *ConfigLoader) GetConfigPath() string {
	return cl.configPath
}

// CreateDefaultConfig creates a default configuration file if it doesn't exist
func CreateDefaultConfig(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil // File exists
	}

	defaultConfig := `# Financial Dashboard Configuration
# Edit this file to manage your assets. Changes are picked up automatically.
#
# For assets with a symbol (crypto/stocks), current_balance is calculated automatically:
#   current_balance = real-time price × units
#
# For assets without real-time prices, set current_balance manually.
#
# Derived fields (calculated automatically):
#   - Amount (gain/loss) = current_balance - opening_balance
#   - Yield = (amount / opening_balance) × 100

[[assets]]
name = "Bitcoin"
platform = "Coinbase"
risk_level = "High"
classification = "Crypto"
opening_balance = 10000.00
units = 0.15
symbol = "BTC"

[[assets]]
name = "Ethereum"
platform = "Binance"
risk_level = "High"
classification = "Crypto"
opening_balance = 5000.00
units = 2.0
symbol = "ETH"

[[assets]]
name = "Apple Inc."
platform = "Fidelity"
risk_level = "Medium"
classification = "Stock"
opening_balance = 15000.00
units = 100
symbol = "AAPL"

[[assets]]
name = "Microsoft"
platform = "Fidelity"
risk_level = "Medium"
classification = "Stock"
opening_balance = 20000.00
units = 60
symbol = "MSFT"

[[assets]]
name = "Treasury Bonds"
platform = "TreasuryDirect"
risk_level = "Low"
classification = "Bond"
opening_balance = 25000.00
current_balance = 26250.00
units = 25
symbol = ""

[[assets]]
name = "Savings Account"
platform = "Chase"
risk_level = "Low"
classification = "Cash"
opening_balance = 10000.00
current_balance = 10450.00
units = 1
symbol = ""

[[assets]]
name = "Solana"
platform = "Phantom"
risk_level = "High"
classification = "Crypto"
opening_balance = 3000.00
units = 30
symbol = "SOL"
`
	return os.WriteFile(path, []byte(defaultConfig), 0644)
}
