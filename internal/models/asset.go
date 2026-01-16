package models

// RiskLevel represents the risk classification of an asset
type RiskLevel string

const (
	RiskLow    RiskLevel = "Low"
	RiskMedium RiskLevel = "Medium"
	RiskHigh   RiskLevel = "High"
)

// Classification represents the type of asset
type Classification string

const (
	ClassCrypto     Classification = "Crypto"
	ClassStock      Classification = "Stock"
	ClassBond       Classification = "Bond"
	ClassCash       Classification = "Cash"
	ClassRealEstate Classification = "RealEstate"
	ClassOther      Classification = "Other"
)

// Asset represents a single financial asset
type Asset struct {
	Name           string         `toml:"name"`
	Platform       string         `toml:"platform"`
	RiskLevel      RiskLevel      `toml:"risk_level"`
	Classification Classification `toml:"classification"`
	OpeningBalance float64        `toml:"opening_balance"`
	CurrentBalance float64        `toml:"current_balance"` // Manual override for assets without real-time prices
	Units          float64        `toml:"units"`           // Number of units held
	Symbol         string         `toml:"symbol"`          // For crypto/stocks to fetch real-time prices

	// Calculated fields (not stored in config)
	LivePrice float64 `toml:"-"` // Real-time price per unit
}

// GetCurrentBalance returns the current balance, calculated from live price if available
func (a *Asset) GetCurrentBalance() float64 {
	if a.LivePrice > 0 && a.Units > 0 {
		return a.LivePrice * a.Units
	}
	return a.CurrentBalance // Fallback to manual value
}

// Amount returns the difference between CurrentBalance and OpeningBalance (gain/loss)
func (a *Asset) Amount() float64 {
	return a.GetCurrentBalance() - a.OpeningBalance
}

// Yield returns the percentage gain/loss
func (a *Asset) Yield() float64 {
	if a.OpeningBalance == 0 {
		return 0
	}
	return (a.Amount() / a.OpeningBalance) * 100
}

// PortfolioConfig represents the entire portfolio configuration
type PortfolioConfig struct {
	Assets []Asset `toml:"assets"`
}

// GetTotalValue returns the total current value of all assets
func (p *PortfolioConfig) GetTotalValue() float64 {
	total := 0.0
	for i := range p.Assets {
		total += p.Assets[i].GetCurrentBalance()
	}
	return total
}

// GetValueByRiskLevel returns a map of risk levels to total values
func (p *PortfolioConfig) GetValueByRiskLevel() map[RiskLevel]float64 {
	result := make(map[RiskLevel]float64)
	for i := range p.Assets {
		result[p.Assets[i].RiskLevel] += p.Assets[i].GetCurrentBalance()
	}
	return result
}

// GetValueByName returns a map of asset names to current values
func (p *PortfolioConfig) GetValueByName() map[string]float64 {
	result := make(map[string]float64)
	for i := range p.Assets {
		result[p.Assets[i].Name] += p.Assets[i].GetCurrentBalance()
	}
	return result
}

// GetValueByClassification returns a map of classifications to total values
func (p *PortfolioConfig) GetValueByClassification() map[Classification]float64 {
	result := make(map[Classification]float64)
	for i := range p.Assets {
		result[p.Assets[i].Classification] += p.Assets[i].GetCurrentBalance()
	}
	return result
}

// UpdatePrices updates the live prices for all assets based on the price map
func (p *PortfolioConfig) UpdatePrices(prices map[string]float64) {
	for i := range p.Assets {
		if p.Assets[i].Symbol != "" {
			if price, ok := prices[p.Assets[i].Symbol]; ok {
				p.Assets[i].LivePrice = price
			}
		}
	}
}
