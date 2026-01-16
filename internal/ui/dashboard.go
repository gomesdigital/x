package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"financial-dashboard/internal/models"
	"financial-dashboard/internal/prices"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Dashboard is the main dashboard view
type Dashboard struct {
	app          *tview.Application
	pages        *tview.Pages
	mainFlex     *tview.Flex
	assetTable   *AssetTable
	riskChart    *tview.TextView
	nameChart    *tview.TextView
	totalValue   *tview.TextView
	statusBar    *tview.TextView
	helpModal    *tview.Modal
	priceFetcher *prices.PriceFetcher
	portfolio    *models.PortfolioConfig
	lastUpdate   time.Time
	configPath   string
}

// NewDashboard creates a new dashboard
func NewDashboard(priceFetcher *prices.PriceFetcher) *Dashboard {
	d := &Dashboard{
		app:          tview.NewApplication(),
		pages:        tview.NewPages(),
		priceFetcher: priceFetcher,
		lastUpdate:   time.Now(),
	}

	d.setupUI()
	return d
}

// setupUI initializes all UI components
func (d *Dashboard) setupUI() {
	// Create asset table
	d.assetTable = NewAssetTable(d.priceFetcher)

	// Create bar charts as text views
	d.riskChart = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	d.riskChart.SetBorder(true).
		SetTitle(" Risk Distribution ").
		SetBorderColor(tcell.ColorBlue)

	d.nameChart = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	d.nameChart.SetBorder(true).
		SetTitle(" Asset Allocation ").
		SetBorderColor(tcell.ColorBlue)

	// Create total value display
	d.totalValue = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	d.totalValue.SetBorder(true).
		SetTitle(" Portfolio Summary ").
		SetBorderColor(tcell.ColorGreen)

	// Create status bar
	d.statusBar = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	d.statusBar.SetBackgroundColor(tcell.ColorDarkBlue)

	// Create help modal
	d.helpModal = tview.NewModal().
		SetText("Financial Dashboard Help\n\n" +
			"Navigation:\n" +
			"  j/↓     - Move down\n" +
			"  k/↑     - Move up\n" +
			"  g       - Go to top\n" +
			"  G       - Go to bottom\n" +
			"  Ctrl+D  - Half page down\n" +
			"  Ctrl+U  - Half page up\n" +
			"  Enter   - View asset details\n" +
			"  Tab     - Switch panels\n\n" +
			"Views:\n" +
			"  1       - Main view (charts + table)\n" +
			"  2       - Table only view\n" +
			"  3       - Charts only view (full size)\n\n" +
			"Actions:\n" +
			"  e       - Edit config\n" +
			"  r       - Refresh data\n" +
			"  ?       - Show this help\n" +
			"  q       - Quit\n\n" +
			"Config is auto-reloaded when changed.").
		AddButtons([]string{"Close"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			d.pages.HidePage("help")
		})

	// Layout setup
	d.setupLayout()
	d.setupKeyBindings()
}

// setupLayout creates the dashboard layout
func (d *Dashboard) setupLayout() {
	// Top section: Portfolio summary (left) + Charts (right)
	topSection := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(d.totalValue, 30, 0, false). // Portfolio summary on left (fixed width)
		AddItem(d.riskChart, 0, 1, false).   // Risk chart
		AddItem(d.nameChart, 0, 1, false)    // Asset allocation chart

	// Dashboard-only view (no table)
	dashboardView := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(topSection, 0, 1, false).
		AddItem(d.statusBar, 1, 0, false)

	// Table view
	tableView := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(d.assetTable, 0, 1, true).
		AddItem(d.statusBar, 1, 0, false)

	// Combined view (default) - top section + table below
	d.mainFlex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(topSection, 14, 0, false).
		AddItem(d.assetTable, 0, 1, true).
		AddItem(d.statusBar, 1, 0, false)

	// Charts-only view (full screen)
	chartsOnlyView := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(topSection, 0, 1, false).
		AddItem(d.statusBar, 1, 0, false)

	// Add pages
	d.pages.AddPage("main", d.mainFlex, true, true)
	d.pages.AddPage("dashboard", dashboardView, true, false)
	d.pages.AddPage("charts", chartsOnlyView, true, false)
	d.pages.AddPage("table", tableView, true, false)
	d.pages.AddPage("help", d.helpModal, true, false)
}

// setupKeyBindings sets up global key bindings
func (d *Dashboard) setupKeyBindings() {
	d.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q':
				d.app.Stop()
				return nil
			case '?':
				d.pages.ShowPage("help")
				return nil
			case '1':
				d.pages.SwitchToPage("main")
				d.app.SetFocus(d.assetTable)
				d.updateStatusBar("Switched to main view")
				return nil
			case '2':
				d.pages.SwitchToPage("table")
				d.app.SetFocus(d.assetTable)
				d.updateStatusBar("Switched to table view")
				return nil
			case '3':
				d.pages.SwitchToPage("charts")
				d.updateStatusBar("Switched to charts view (full size)")
				return nil
			case 'r':
				d.Refresh()
				d.updateStatusBar("Refreshed data")
				return nil
			case 'e':
				d.openConfigInEditor()
				return nil
			}
		case tcell.KeyTab:
			// Could implement focus cycling here
			return nil
		case tcell.KeyEscape:
			d.pages.HidePage("help")
			return nil
		}
		return event
	})
}

// SetPortfolio sets the portfolio data and refreshes the display
func (d *Dashboard) SetPortfolio(portfolio *models.PortfolioConfig) {
	d.portfolio = portfolio
	d.Refresh()
}

// SetConfigPath sets the path to the configuration file
func (d *Dashboard) SetConfigPath(path string) {
	d.configPath = path
}

// openConfigInEditor opens the config file in the user's default editor
func (d *Dashboard) openConfigInEditor() {
	if d.configPath == "" {
		d.updateStatusBar("[red]Error: No config file path set[-]")
		return
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		d.updateStatusBar("[red]Error: $EDITOR environment variable not set[-]")
		return
	}

	d.updateStatusBar(fmt.Sprintf("Opening %s in %s...", d.configPath, editor))

	// Suspend the application to run the editor
	d.app.Suspend(func() {
		cmd := exec.Command(editor, d.configPath)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		if err != nil {
			fmt.Printf("Editor error: %v\n", err)
			fmt.Println("Press Enter to continue...")
			fmt.Scanln()
		}
	})

	d.updateStatusBar("Editor closed. Config will auto-reload if changed.")
}

// Refresh refreshes all dashboard components
func (d *Dashboard) Refresh() {
	if d.portfolio == nil {
		return
	}

	d.lastUpdate = time.Now()

	// Update live prices on portfolio assets
	if d.priceFetcher != nil {
		prices := make(map[string]float64)
		for symbol, priceData := range d.priceFetcher.GetAllPrices() {
			prices[symbol] = priceData.Price
		}
		d.portfolio.UpdatePrices(prices)
	}

	// Update asset table
	d.assetTable.SetAssets(d.portfolio.Assets)

	// Update total value display
	d.updateTotalValue()

	// Update charts
	d.updateRiskChart()
	d.updateNameChart()

	// Update status bar with connection status
	statusMsg := fmt.Sprintf("Last updated: %s", d.lastUpdate.Format("15:04:05"))
	if d.priceFetcher != nil && !d.priceFetcher.IsConnected() {
		statusMsg = "[red::b]NO CONNECTION[-:-:-] | " + statusMsg
	}
	d.updateStatusBar(statusMsg)
}

// updateTotalValue updates the total portfolio value display
func (d *Dashboard) updateTotalValue() {
	total := d.portfolio.GetTotalValue()

	// Calculate overall gain/loss
	totalOpening := 0.0
	for _, asset := range d.portfolio.Assets {
		totalOpening += asset.OpeningBalance
	}

	change := total - totalOpening
	changePercent := 0.0
	if totalOpening > 0 {
		changePercent = (change / totalOpening) * 100
	}

	changeColor := "green"
	changeSign := "+"
	if change < 0 {
		changeColor = "red"
		changeSign = ""
	}

	// Count assets by type
	cryptoCount := 0
	stockCount := 0
	otherCount := 0
	for _, asset := range d.portfolio.Assets {
		switch asset.Classification {
		case models.ClassCrypto:
			cryptoCount++
		case models.ClassStock:
			stockCount++
		default:
			otherCount++
		}
	}

	var lines []string
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf(" [green::b]$%.2f[-:-:-]", total))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf(" [%s]%s$%.2f[-]", changeColor, changeSign, change))
	lines = append(lines, fmt.Sprintf(" [%s]%s%.2f%%[-]", changeColor, changeSign, changePercent))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf(" [yellow]Assets:[-]  %d", len(d.portfolio.Assets)))
	lines = append(lines, fmt.Sprintf(" [#ff8800]Crypto:[-]  %d", cryptoCount))
	lines = append(lines, fmt.Sprintf(" [#0088ff]Stocks:[-]  %d", stockCount))
	lines = append(lines, fmt.Sprintf(" [#888888]Other:[-]   %d", otherCount))

	d.totalValue.SetText(strings.Join(lines, "\n"))
}

// updateRiskChart updates the risk distribution chart
func (d *Dashboard) updateRiskChart() {
	riskData := d.portfolio.GetValueByRiskLevel()

	// Convert to string map for chart
	data := make(map[string]float64)
	for k, v := range riskData {
		data[string(k)] = v
	}

	// High contrast colors for risk levels
	colors := map[string]string{
		"Low":    "#00ff00", // Bright Green
		"Medium": "#ffff00", // Bright Yellow
		"High":   "#ff0000", // Bright Red
	}

	d.riskChart.SetText(d.createBarChart(data, colors))
}

// updateNameChart updates the asset allocation chart
func (d *Dashboard) updateNameChart() {
	nameData := d.portfolio.GetValueByName()

	// High contrast color palette
	colorPalette := []string{
		"#ff0000", // Bright Red
		"#00ffff", // Cyan
		"#ffff00", // Bright Yellow
		"#ff00ff", // Magenta
		"#00ff00", // Bright Green
		"#ff8000", // Orange
		"#0080ff", // Sky Blue
		"#ff0080", // Hot Pink
		"#80ff00", // Lime
		"#8000ff", // Purple
		"#00ff80", // Spring Green
		"#ffffff", // White
	}

	colors := make(map[string]string)
	i := 0
	for name := range nameData {
		colors[name] = colorPalette[i%len(colorPalette)]
		i++
	}

	d.nameChart.SetText(d.createBarChart(nameData, colors))
}

// Braille bar characters for smooth horizontal bars
const (
	brailleFull  = '⣿' // 0x28FF - all 8 dots (full block)
	brailleLeft  = '⡇' // 0x2847 - left column only
	brailleEmpty = '⠀' // 0x2800 - empty (for padding)
)

// createBarChart creates a horizontal bar chart using Braille characters for fine detail
func (d *Dashboard) createBarChart(data map[string]float64, colors map[string]string) string {
	if len(data) == 0 {
		return "No data available"
	}

	total := 0.0
	for _, v := range data {
		total += v
	}

	// Sort by value descending
	type kv struct {
		Key   string
		Value float64
	}
	var sorted []kv
	for k, v := range data {
		sorted = append(sorted, kv{k, v})
	}
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Value > sorted[i].Value {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	var lines []string

	// Bar width in characters (fixed width, labels align after this)
	barWidthChars := 20
	maxBarUnits := barWidthChars * 2 // 2 braille units per character

	for _, item := range sorted {
		percentage := item.Value / total * 100

		// Calculate filled units with 2x precision
		filledUnits := int((percentage / 100.0) * float64(maxBarUnits))
		if filledUnits < 1 && item.Value > 0 {
			filledUnits = 1
		}
		if filledUnits > maxBarUnits {
			filledUnits = maxBarUnits
		}

		color := "#ffffff"
		if c, ok := colors[item.Key]; ok {
			color = c
		}

		// Build the filled portion of the bar
		var bar strings.Builder
		fullChars := filledUnits / 2
		hasHalf := filledUnits%2 == 1

		for i := 0; i < fullChars; i++ {
			bar.WriteRune(brailleFull)
		}
		if hasHalf {
			bar.WriteRune(brailleLeft)
			fullChars++ // Count the half char for padding calculation
		}

		// Pad with empty braille to align labels
		padding := barWidthChars - fullChars
		for i := 0; i < padding; i++ {
			bar.WriteRune(' ')
		}

		// Format name - truncate if needed
		name := item.Key
		if len(name) > 12 {
			name = name[:12]
		}

		line := fmt.Sprintf("[%s]%s[-] %-12s [#ffff00]$%10.2f[-] [#aaaaaa]%5.1f%%[-]",
			color, bar.String(), name, item.Value, percentage)
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("[#00ffff::b]Total: $%.2f[-]", total))

	return strings.Join(lines, "\n")
}

// updateStatusBar updates the status bar text
func (d *Dashboard) updateStatusBar(message string) {
	d.statusBar.SetText(fmt.Sprintf(" [yellow]Financial Dashboard[white] | %s | [gray]e: edit config, ?: help, q: quit[white]", message))
}

// Run starts the dashboard application
func (d *Dashboard) Run() error {
	d.app.SetRoot(d.pages, true)
	d.app.SetFocus(d.assetTable)
	d.updateStatusBar("Ready")
	return d.app.Run()
}

// GetApp returns the tview application
func (d *Dashboard) GetApp() *tview.Application {
	return d.app
}

// QueueUpdateDraw queues an update to the display
func (d *Dashboard) QueueUpdateDraw(f func()) {
	d.app.QueueUpdateDraw(f)
}
