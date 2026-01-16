package ui

import (
	"fmt"
	"strings"

	"financial-dashboard/internal/models"
	"financial-dashboard/internal/prices"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// AssetTable is a table view for displaying assets with vim keybindings
type AssetTable struct {
	*tview.Table
	assets       []models.Asset
	priceFetcher *prices.PriceFetcher
	selectedRow  int
	onSelect     func(asset *models.Asset)
}

// NewAssetTable creates a new asset table
func NewAssetTable(priceFetcher *prices.PriceFetcher) *AssetTable {
	table := &AssetTable{
		Table:        tview.NewTable(),
		priceFetcher: priceFetcher,
		selectedRow:  1,
	}

	table.SetBorder(true).
		SetTitle(" Assets (j/k: navigate, g/G: top/bottom, /: search, Enter: details) ").
		SetTitleAlign(tview.AlignLeft)

	table.SetSelectable(true, false)
	table.SetSelectedStyle(tcell.StyleDefault.
		Background(tcell.ColorDarkCyan).
		Foreground(tcell.ColorWhite))

	table.setupHeaders()
	table.setupVimBindings()

	return table
}

// Column expansion weights for responsive layout
var columnExpansions = []int{2, 2, 1, 1, 1, 1, 1, 1, 1, 1, 1}

// setupHeaders sets up the table headers (always left-aligned)
func (t *AssetTable) setupHeaders() {
	headers := []string{"Name", "Platform", "Risk", "Type", "Opening", "Current", "Amount", "Units", "Yield", "Price", "Change"}

	headerStyle := tcell.StyleDefault.
		Foreground(tcell.ColorYellow).
		Bold(true)

	for col, header := range headers {
		expansion := 1
		if col < len(columnExpansions) {
			expansion = columnExpansions[col]
		}
		cell := tview.NewTableCell(header).
			SetStyle(headerStyle).
			SetSelectable(false).
			SetAlign(tview.AlignLeft).
			SetExpansion(expansion)
		t.SetCell(0, col, cell)
	}

	// Fix header row so it doesn't scroll
	t.SetFixed(1, 0)
}

// setupVimBindings sets up vim-like key bindings
func (t *AssetTable) setupVimBindings() {
	t.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		row, _ := t.GetSelection()
		rowCount := t.GetRowCount()

		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'j': // Move down
				if row < rowCount-1 {
					t.Select(row+1, 0)
				}
				return nil
			case 'k': // Move up
				if row > 1 {
					t.Select(row-1, 0)
				}
				return nil
			case 'g': // Go to top
				t.Select(1, 0)
				return nil
			case 'G': // Go to bottom
				t.Select(rowCount-1, 0)
				return nil
			case 'H': // Go to high (top of visible)
				t.Select(1, 0)
				return nil
			case 'L': // Go to low (bottom of visible)
				t.Select(rowCount-1, 0)
				return nil
			case 'M': // Go to middle
				middle := (rowCount - 1) / 2
				if middle < 1 {
					middle = 1
				}
				t.Select(middle, 0)
				return nil
			}
		case tcell.KeyCtrlD: // Half page down
			newRow := row + 10
			if newRow >= rowCount {
				newRow = rowCount - 1
			}
			t.Select(newRow, 0)
			return nil
		case tcell.KeyCtrlU: // Half page up
			newRow := row - 10
			if newRow < 1 {
				newRow = 1
			}
			t.Select(newRow, 0)
			return nil
		case tcell.KeyDown:
			if row < rowCount-1 {
				t.Select(row+1, 0)
			}
			return nil
		case tcell.KeyUp:
			if row > 1 {
				t.Select(row-1, 0)
			}
			return nil
		}

		return event
	})
}

// SetAssets updates the table with new asset data
func (t *AssetTable) SetAssets(assets []models.Asset) {
	t.assets = assets
	t.Refresh()
}

// Refresh refreshes the table display
func (t *AssetTable) Refresh() {
	// Clear existing rows (but keep header)
	for row := t.GetRowCount() - 1; row >= 1; row-- {
		t.RemoveRow(row)
	}

	for i := range t.assets {
		asset := &t.assets[i] // Use pointer to allow modification
		row := i + 1

		// Get risk color
		riskColor := getRiskColor(asset.RiskLevel)

		// Get classification color
		classColor := getClassificationColor(asset.Classification)

		// Get real-time price if available and update asset's LivePrice
		priceStr := "N/A"
		changeStr := "N/A"
		priceColor := tcell.ColorWhite
		changeColor := tcell.ColorWhite
		var yieldColor tcell.Color

		if t.priceFetcher != nil && asset.Symbol != "" {
			if priceData, ok := t.priceFetcher.GetPrice(asset.Symbol); ok {
				asset.LivePrice = priceData.Price // Set live price for calculations
				priceStr = fmt.Sprintf("$%.2f", priceData.Price)
				changeStr = fmt.Sprintf("%.2f%%", priceData.Change24h)
				if priceData.Change24h >= 0 {
					changeColor = tcell.ColorGreen
					changeStr = "+" + changeStr
				} else {
					changeColor = tcell.ColorRed
				}
			}
		}

		// Get calculated values
		currentBalance := asset.GetCurrentBalance()
		amount := asset.Amount()
		yieldPct := asset.Yield()

		// Amount color (green for gain, red for loss)
		amountColor := tcell.ColorGreen
		amountStr := fmt.Sprintf("+$%.2f", amount)
		if amount < 0 {
			amountColor = tcell.ColorRed
			amountStr = fmt.Sprintf("-$%.2f", -amount)
		}

		// Yield color
		yieldColor = tcell.ColorGreen
		if yieldPct < 0 {
			yieldColor = tcell.ColorRed
		}

		// Add cells with expansion to stretch across viewport (all left-aligned)
		t.SetCell(row, 0, tview.NewTableCell(asset.Name).SetTextColor(tcell.ColorWhite).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[0]))
		t.SetCell(row, 1, tview.NewTableCell(asset.Platform).SetTextColor(tcell.ColorLightGray).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[1]))
		t.SetCell(row, 2, tview.NewTableCell(string(asset.RiskLevel)).SetTextColor(riskColor).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[2]))
		t.SetCell(row, 3, tview.NewTableCell(string(asset.Classification)).SetTextColor(classColor).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[3]))
		t.SetCell(row, 4, tview.NewTableCell(fmt.Sprintf("$%.2f", asset.OpeningBalance)).SetTextColor(tcell.ColorWhite).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[4]))
		t.SetCell(row, 5, tview.NewTableCell(fmt.Sprintf("$%.2f", currentBalance)).SetTextColor(tcell.ColorWhite).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[5]))
		t.SetCell(row, 6, tview.NewTableCell(amountStr).SetTextColor(amountColor).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[6]))
		t.SetCell(row, 7, tview.NewTableCell(fmt.Sprintf("%.4f", asset.Units)).SetTextColor(tcell.ColorWhite).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[7]))
		t.SetCell(row, 8, tview.NewTableCell(fmt.Sprintf("%.2f%%", yieldPct)).SetTextColor(yieldColor).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[8]))
		t.SetCell(row, 9, tview.NewTableCell(priceStr).SetTextColor(priceColor).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[9]))
		t.SetCell(row, 10, tview.NewTableCell(changeStr).SetTextColor(changeColor).SetAlign(tview.AlignLeft).SetExpansion(columnExpansions[10]))
	}

	// Select first data row if available
	if len(t.assets) > 0 {
		t.Select(1, 0)
	}
}

// GetSelectedAsset returns the currently selected asset
func (t *AssetTable) GetSelectedAsset() *models.Asset {
	row, _ := t.GetSelection()
	if row > 0 && row <= len(t.assets) {
		return &t.assets[row-1]
	}
	return nil
}

// SetOnSelect sets the callback for when an asset is selected
func (t *AssetTable) SetOnSelect(callback func(asset *models.Asset)) {
	t.onSelect = callback
	t.SetSelectedFunc(func(row, col int) {
		if row > 0 && row <= len(t.assets) {
			callback(&t.assets[row-1])
		}
	})
}

// getRiskColor returns the color for a risk level
func getRiskColor(risk models.RiskLevel) tcell.Color {
	switch risk {
	case models.RiskLow:
		return tcell.ColorGreen
	case models.RiskMedium:
		return tcell.ColorYellow
	case models.RiskHigh:
		return tcell.ColorRed
	default:
		return tcell.ColorWhite
	}
}

// getClassificationColor returns the color for a classification
func getClassificationColor(class models.Classification) tcell.Color {
	switch class {
	case models.ClassCrypto:
		return tcell.ColorOrange
	case models.ClassStock:
		return tcell.ColorBlue
	case models.ClassBond:
		return tcell.ColorPurple
	case models.ClassCash:
		return tcell.ColorGreen
	case models.ClassRealEstate:
		return tcell.ColorTeal
	default:
		return tcell.ColorWhite
	}
}

// CreateAssetDetailView creates a detailed view for a single asset
func CreateAssetDetailView(asset *models.Asset, priceData *prices.PriceData) *tview.TextView {
	view := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	view.SetBorder(true).
		SetTitle(fmt.Sprintf(" %s Details ", asset.Name))

	// Get calculated values
	currentBalance := asset.GetCurrentBalance()
	amount := asset.Amount()
	yieldPct := asset.Yield()

	var lines []string
	lines = append(lines, fmt.Sprintf("[yellow]Name:[white]           %s", asset.Name))
	lines = append(lines, fmt.Sprintf("[yellow]Platform:[white]       %s", asset.Platform))
	lines = append(lines, fmt.Sprintf("[yellow]Risk Level:[white]     %s", asset.RiskLevel))
	lines = append(lines, fmt.Sprintf("[yellow]Classification:[white] %s", asset.Classification))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("[yellow]Opening Balance:[white] $%.2f", asset.OpeningBalance))
	lines = append(lines, fmt.Sprintf("[yellow]Current Balance:[white] $%.2f", currentBalance))

	// Display amount (gain/loss)
	amountColor := "green"
	if amount < 0 {
		amountColor = "red"
	}
	lines = append(lines, fmt.Sprintf("[yellow]Amount (Gain/Loss):[white] [%s]$%.2f[white]", amountColor, amount))
	lines = append(lines, fmt.Sprintf("[yellow]Units:[white]           %.4f", asset.Units))

	yieldColor := "green"
	if yieldPct < 0 {
		yieldColor = "red"
	}
	lines = append(lines, fmt.Sprintf("[yellow]Yield:[white]           [%s]%.2f%%[white]", yieldColor, yieldPct))

	if priceData != nil {
		lines = append(lines, "")
		lines = append(lines, "[cyan]Real-Time Price Data:[white]")
		lines = append(lines, fmt.Sprintf("[yellow]Symbol:[white]          %s", priceData.Symbol))
		lines = append(lines, fmt.Sprintf("[yellow]Price:[white]           $%.2f", priceData.Price))

		changeColor := "green"
		if priceData.Change24h < 0 {
			changeColor = "red"
		}
		lines = append(lines, fmt.Sprintf("[yellow]24h Change:[white]     [%s]%.2f%%[white]", changeColor, priceData.Change24h))
		lines = append(lines, fmt.Sprintf("[yellow]Last Updated:[white]   %s", priceData.UpdatedAt.Format("15:04:05")))
	}

	view.SetText(strings.Join(lines, "\n"))
	return view
}
