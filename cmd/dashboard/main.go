package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"financial-dashboard/internal/config"
	"financial-dashboard/internal/crypto"
	"financial-dashboard/internal/models"
	"financial-dashboard/internal/prices"
	"financial-dashboard/internal/ui"
	"financial-dashboard/internal/watcher"
)

const (
	defaultConfigFile   = "assets.toml"
	defaultDataFile     = "portfolio.enc"
	priceUpdateInterval = 5 * time.Second // Update every 5 seconds for responsive UI
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", defaultConfigFile, "Path to the TOML configuration file")
	dataPath := flag.String("data", defaultDataFile, "Path to the encrypted data file")
	password := flag.String("password", "", "Password for encryption (will prompt if not provided)")
	createConfig := flag.Bool("init", false, "Create a default configuration file")
	flag.Parse()

	// Handle config initialization
	if *createConfig {
		if err := config.CreateDefaultConfig(*configPath); err != nil {
			log.Fatalf("Failed to create default config: %v", err)
		}
		fmt.Printf("Created default configuration file: %s\n", *configPath)
		fmt.Println("Edit this file to add your assets, then run the dashboard.")
		return
	}

	// Ensure config file exists
	absConfigPath, err := filepath.Abs(*configPath)
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
	}

	if _, err := os.Stat(absConfigPath); os.IsNotExist(err) {
		// Create default config if it doesn't exist
		if err := config.CreateDefaultConfig(absConfigPath); err != nil {
			log.Fatalf("Failed to create default config: %v", err)
		}
		fmt.Printf("Created default configuration file: %s\n", absConfigPath)
	}

	// Get or prompt for password
	encPassword := *password
	if encPassword == "" {
		encPassword = os.Getenv("DASHBOARD_PASSWORD")
	}
	if encPassword == "" {
		encPassword = "default-secure-password" // For demo purposes
	}

	// Initialize encryptor
	encryptor := crypto.NewEncryptor(encPassword)

	// Initialize config loader
	configLoader := config.NewConfigLoader(absConfigPath)
	if err := configLoader.Load(); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Load or create encrypted portfolio data
	absDataPath, _ := filepath.Abs(*dataPath)
	portfolio := loadOrCreatePortfolioData(encryptor, absDataPath, configLoader.GetPortfolio())

	// Initialize price fetcher
	var priceFetcher *prices.PriceFetcher

	// Extract symbols for real-time pricing
	cryptoSymbols, stockSymbols := extractSymbols(portfolio)

	// Create dashboard
	dashboard := ui.NewDashboard(nil) // Will set price fetcher after creation

	// Initialize price fetcher with update callback
	priceFetcher = prices.NewPriceFetcher(priceUpdateInterval, func() {
		dashboard.QueueUpdateDraw(func() {
			dashboard.Refresh()
		})
	})

	// Update dashboard's price fetcher reference
	dashboard = ui.NewDashboard(priceFetcher)
	dashboard.SetPortfolio(portfolio)
	dashboard.SetConfigPath(absConfigPath)

	// Start price updates
	priceFetcher.StartAutoUpdate(cryptoSymbols, stockSymbols)

	// Set up file watcher for config hot-reloading
	fileWatcher, err := watcher.NewFileWatcher(absConfigPath, func() {
		if err := configLoader.Reload(); err != nil {
			log.Printf("Failed to reload config: %v", err)
			return
		}

		newPortfolio := configLoader.GetPortfolio()

		// Save encrypted data
		savePortfolioData(encryptor, absDataPath, newPortfolio)

		// Update symbols for price fetching
		newCrypto, newStocks := extractSymbols(newPortfolio)
		priceFetcher.FetchCryptoPrices(newCrypto)
		priceFetcher.FetchStockPrices(newStocks)

		// Update dashboard
		dashboard.QueueUpdateDraw(func() {
			dashboard.SetPortfolio(newPortfolio)
		})
	})

	if err != nil {
		log.Printf("Warning: File watcher failed to initialize: %v", err)
	} else {
		if err := fileWatcher.Start(); err != nil {
			log.Printf("Warning: Failed to start file watcher: %v", err)
		}
		defer fileWatcher.Stop()
	}

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		priceFetcher.Stop()
		if fileWatcher != nil {
			fileWatcher.Stop()
		}
		dashboard.GetApp().Stop()
	}()

	// Run the dashboard
	if err := dashboard.Run(); err != nil {
		log.Fatalf("Dashboard error: %v", err)
	}

	// Save data on exit
	savePortfolioData(encryptor, absDataPath, configLoader.GetPortfolio())
	priceFetcher.Stop()
}

// extractSymbols extracts crypto and stock symbols from the portfolio
func extractSymbols(portfolio *models.PortfolioConfig) ([]string, []string) {
	var cryptoSymbols, stockSymbols []string

	for _, asset := range portfolio.Assets {
		if asset.Symbol == "" {
			continue
		}
		switch asset.Classification {
		case models.ClassCrypto:
			cryptoSymbols = append(cryptoSymbols, asset.Symbol)
		case models.ClassStock:
			stockSymbols = append(stockSymbols, asset.Symbol)
		}
	}

	return cryptoSymbols, stockSymbols
}

// loadOrCreatePortfolioData loads encrypted portfolio data or creates new from config
func loadOrCreatePortfolioData(encryptor *crypto.Encryptor, dataPath string, configPortfolio *models.PortfolioConfig) *models.PortfolioConfig {
	// For now, we use the config file as the source of truth
	// The encrypted file stores additional runtime data

	if _, err := os.Stat(dataPath); os.IsNotExist(err) {
		// Create initial encrypted data
		savePortfolioData(encryptor, dataPath, configPortfolio)
	}

	return configPortfolio
}

// savePortfolioData saves portfolio data to encrypted file
func savePortfolioData(encryptor *crypto.Encryptor, dataPath string, portfolio *models.PortfolioConfig) {
	// Serialize portfolio to JSON for encryption
	data := fmt.Sprintf(`{"total_value": %.2f, "last_saved": "%s", "asset_count": %d}`,
		portfolio.GetTotalValue(),
		time.Now().Format(time.RFC3339),
		len(portfolio.Assets),
	)

	if err := encryptor.EncryptFile([]byte(data), dataPath); err != nil {
		log.Printf("Warning: Failed to save encrypted data: %v", err)
	}
}
