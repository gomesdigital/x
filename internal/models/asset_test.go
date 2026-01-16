package models

import (
	"testing"
)

func TestPortfolioGetTotalValue(t *testing.T) {
	portfolio := &PortfolioConfig{
		Assets: []Asset{
			{Name: "Asset1", CurrentBalance: 1000.0},
			{Name: "Asset2", CurrentBalance: 2000.0},
			{Name: "Asset3", CurrentBalance: 3000.0},
		},
	}

	expected := 6000.0
	got := portfolio.GetTotalValue()

	if got != expected {
		t.Errorf("GetTotalValue() = %v, want %v", got, expected)
	}
}

func TestPortfolioGetValueByRiskLevel(t *testing.T) {
	portfolio := &PortfolioConfig{
		Assets: []Asset{
			{Name: "Asset1", RiskLevel: RiskLow, CurrentBalance: 1000.0},
			{Name: "Asset2", RiskLevel: RiskMedium, CurrentBalance: 2000.0},
			{Name: "Asset3", RiskLevel: RiskHigh, CurrentBalance: 3000.0},
			{Name: "Asset4", RiskLevel: RiskLow, CurrentBalance: 500.0},
		},
	}

	result := portfolio.GetValueByRiskLevel()

	if result[RiskLow] != 1500.0 {
		t.Errorf("RiskLow value = %v, want %v", result[RiskLow], 1500.0)
	}
	if result[RiskMedium] != 2000.0 {
		t.Errorf("RiskMedium value = %v, want %v", result[RiskMedium], 2000.0)
	}
	if result[RiskHigh] != 3000.0 {
		t.Errorf("RiskHigh value = %v, want %v", result[RiskHigh], 3000.0)
	}
}

func TestPortfolioGetValueByName(t *testing.T) {
	portfolio := &PortfolioConfig{
		Assets: []Asset{
			{Name: "Bitcoin", CurrentBalance: 1000.0},
			{Name: "Ethereum", CurrentBalance: 2000.0},
			{Name: "Bitcoin", CurrentBalance: 500.0}, // Same name, should aggregate
		},
	}

	result := portfolio.GetValueByName()

	if result["Bitcoin"] != 1500.0 {
		t.Errorf("Bitcoin value = %v, want %v", result["Bitcoin"], 1500.0)
	}
	if result["Ethereum"] != 2000.0 {
		t.Errorf("Ethereum value = %v, want %v", result["Ethereum"], 2000.0)
	}
}

func TestPortfolioGetValueByClassification(t *testing.T) {
	portfolio := &PortfolioConfig{
		Assets: []Asset{
			{Name: "BTC", Classification: ClassCrypto, CurrentBalance: 1000.0},
			{Name: "ETH", Classification: ClassCrypto, CurrentBalance: 2000.0},
			{Name: "AAPL", Classification: ClassStock, CurrentBalance: 5000.0},
		},
	}

	result := portfolio.GetValueByClassification()

	if result[ClassCrypto] != 3000.0 {
		t.Errorf("Crypto value = %v, want %v", result[ClassCrypto], 3000.0)
	}
	if result[ClassStock] != 5000.0 {
		t.Errorf("Stock value = %v, want %v", result[ClassStock], 5000.0)
	}
}

func TestEmptyPortfolio(t *testing.T) {
	portfolio := &PortfolioConfig{}

	if portfolio.GetTotalValue() != 0.0 {
		t.Errorf("Empty portfolio total value should be 0")
	}

	if len(portfolio.GetValueByRiskLevel()) != 0 {
		t.Errorf("Empty portfolio risk level map should be empty")
	}

	if len(portfolio.GetValueByName()) != 0 {
		t.Errorf("Empty portfolio name map should be empty")
	}
}
