package config

import (
	"os"
	"path/filepath"
	"testing"

	"financial-dashboard/internal/models"
)

func TestCreateDefaultConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "test-assets.toml")

	// Create default config
	err := CreateDefaultConfig(configPath)
	if err != nil {
		t.Fatalf("CreateDefaultConfig failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatal("Config file was not created")
	}

	// Load and verify content
	loader := NewConfigLoader(configPath)
	if err := loader.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	portfolio := loader.GetPortfolio()
	if len(portfolio.Assets) == 0 {
		t.Error("Default config should have assets")
	}
}

func TestLoadConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "load-test.toml")

	configContent := `
[[assets]]
name = "Test Asset"
platform = "Test Platform"
risk_level = "Medium"
classification = "Stock"
opening_balance = 1000.00
current_balance = 1100.00
amount = 10
yield = 10.0
symbol = "TEST"
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	loader := NewConfigLoader(configPath)
	if err := loader.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	portfolio := loader.GetPortfolio()
	if len(portfolio.Assets) != 1 {
		t.Fatalf("Expected 1 asset, got %d", len(portfolio.Assets))
	}

	asset := portfolio.Assets[0]
	if asset.Name != "Test Asset" {
		t.Errorf("Name = %s, want 'Test Asset'", asset.Name)
	}
	if asset.Platform != "Test Platform" {
		t.Errorf("Platform = %s, want 'Test Platform'", asset.Platform)
	}
	if asset.RiskLevel != models.RiskMedium {
		t.Errorf("RiskLevel = %s, want Medium", asset.RiskLevel)
	}
	if asset.Classification != models.ClassStock {
		t.Errorf("Classification = %s, want Stock", asset.Classification)
	}
	if asset.OpeningBalance != 1000.00 {
		t.Errorf("OpeningBalance = %f, want 1000.00", asset.OpeningBalance)
	}
	if asset.CurrentBalance != 1100.00 {
		t.Errorf("CurrentBalance = %f, want 1100.00", asset.CurrentBalance)
	}
}

func TestConfigReload(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "reload-test.toml")

	// Initial config
	initialConfig := `
[[assets]]
name = "Initial Asset"
platform = "Platform"
risk_level = "Low"
classification = "Cash"
opening_balance = 500.00
current_balance = 500.00
amount = 500
yield = 0.0
symbol = ""
`
	if err := os.WriteFile(configPath, []byte(initialConfig), 0644); err != nil {
		t.Fatalf("Failed to write initial config: %v", err)
	}

	loader := NewConfigLoader(configPath)
	if err := loader.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loader.GetPortfolio().Assets) != 1 {
		t.Error("Initial load should have 1 asset")
	}

	// Updated config
	updatedConfig := `
[[assets]]
name = "Asset 1"
platform = "Platform"
risk_level = "Low"
classification = "Cash"
opening_balance = 500.00
current_balance = 500.00
amount = 500
yield = 0.0
symbol = ""

[[assets]]
name = "Asset 2"
platform = "Platform"
risk_level = "High"
classification = "Crypto"
opening_balance = 1000.00
current_balance = 1500.00
amount = 1
yield = 50.0
symbol = "BTC"
`
	if err := os.WriteFile(configPath, []byte(updatedConfig), 0644); err != nil {
		t.Fatalf("Failed to write updated config: %v", err)
	}

	// Reload
	if err := loader.Reload(); err != nil {
		t.Fatalf("Reload failed: %v", err)
	}

	if len(loader.GetPortfolio().Assets) != 2 {
		t.Error("After reload should have 2 assets")
	}
}

func TestOnChangeCallback(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "callback-test.toml")

	CreateDefaultConfig(configPath)

	loader := NewConfigLoader(configPath)
	loader.Load()

	callbackCalled := false
	loader.OnChange(func(p *models.PortfolioConfig) {
		callbackCalled = true
	})

	// Reload should trigger callback
	loader.Reload()

	if !callbackCalled {
		t.Error("OnChange callback was not called")
	}
}

func TestLoadMissingFile(t *testing.T) {
	loader := NewConfigLoader("/non/existent/path.toml")
	err := loader.Load()
	if err == nil {
		t.Error("Load should fail for non-existent file")
	}
}

func TestLoadInvalidTOML(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "invalid.toml")

	invalidContent := `this is not valid TOML [[[`
	if err := os.WriteFile(configPath, []byte(invalidContent), 0644); err != nil {
		t.Fatalf("Failed to write invalid config: %v", err)
	}

	loader := NewConfigLoader(configPath)
	err := loader.Load()
	if err == nil {
		t.Error("Load should fail for invalid TOML")
	}
}
