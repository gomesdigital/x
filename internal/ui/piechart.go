package ui

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// PieChartData represents a slice of the pie chart
type PieChartData struct {
	Label string
	Value float64
	Color tcell.Color
}

// PieChart is a custom pie chart widget for tview
type PieChart struct {
	*tview.Box
	data       []PieChartData
	title      string
	showLegend bool
}

// NewPieChart creates a new pie chart
func NewPieChart(title string) *PieChart {
	return &PieChart{
		Box:        tview.NewBox(),
		title:      title,
		showLegend: true,
		data:       make([]PieChartData, 0),
	}
}

// SetData sets the pie chart data
func (p *PieChart) SetData(data []PieChartData) *PieChart {
	p.data = data
	return p
}

// GetTotal returns the total value of all data points
func (p *PieChart) GetTotal() float64 {
	total := 0.0
	for _, d := range p.data {
		total += d.Value
	}
	return total
}

// pieSegment represents a segment of the pie
type pieSegment struct {
	startAngle float64
	endAngle   float64
	color      tcell.Color
	label      string
	value      float64
}

// Braille character encoding:
// Each braille character is a 2x4 dot matrix:
//
//	Dot positions:    Bit values:
//	  0 3              0x01 0x08
//	  1 4              0x02 0x10
//	  2 5              0x04 0x20
//	  6 7              0x40 0x80
//
// Unicode braille starts at U+2800, add bit values to get the character

const brailleBase = 0x2800

// brailleDotBits maps (row, col) to the bit value for that dot
// Row 0-3 (top to bottom), Col 0-1 (left to right)
var brailleDotBits = [4][2]int{
	{0x01, 0x08}, // Row 0
	{0x02, 0x10}, // Row 1
	{0x04, 0x20}, // Row 2
	{0x40, 0x80}, // Row 3
}

// Draw renders the pie chart using Braille characters for maximum detail
// Braille gives us 2x4 dots per character = 8 sub-pixels per character
func (p *PieChart) Draw(screen tcell.Screen) {
	p.Box.DrawForSubclass(screen, p)
	x, y, width, height := p.GetInnerRect()

	if width < 10 || height < 5 {
		return
	}

	total := p.GetTotal()
	if total == 0 {
		return
	}

	// Sort data by value for consistent display
	sortedData := make([]PieChartData, len(p.data))
	copy(sortedData, p.data)
	sort.Slice(sortedData, func(i, j int) bool {
		return sortedData[i].Value > sortedData[j].Value
	})

	// Draw title centered at top
	titleStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	titleX := x + (width-len(p.title))/2
	for i, r := range p.title {
		if titleX+i < x+width {
			screen.SetContent(titleX+i, y, r, nil, titleStyle)
		}
	}

	// Reserve space for legend on the right
	legendWidth := 22
	chartAreaWidth := width - legendWidth - 1
	if chartAreaWidth < 10 {
		chartAreaWidth = width
		legendWidth = 0
	}

	// Available height for chart (excluding title)
	chartHeight := height - 2
	if chartHeight < 3 {
		chartHeight = 3
	}

	// Braille resolution: 2 dots wide x 4 dots tall per character
	// Character cells are roughly 2:1 aspect ratio (height:width in pixels)
	// Each character: 2 dot-columns, 4 dot-rows
	// Effective dot aspect ratio: (charHeight/4) : (charWidth/2) = (2h):(2w) where h≈2w
	// So dots are roughly square when we account for character aspect ratio

	dotsWidth := chartAreaWidth * 2 // 2 dots per character horizontally
	dotsHeight := chartHeight * 4   // 4 dots per character vertically

	// For a perfect circle, we need equal radius in both dimensions
	// But we need to account for the actual aspect ratio of dots
	// Terminal char is ~2:1, so each dot is ~1:1 when we do 2 wide x 4 tall
	// Actually: if char is W wide and H tall (H ≈ 2W), then:
	//   dot width = W/2, dot height = H/4 = 2W/4 = W/2
	// So dots ARE roughly square!

	// Calculate radius (in dots)
	radiusX := dotsWidth/2 - 1
	radiusY := dotsHeight/2 - 1

	// Use the smaller radius to ensure circle fits
	radius := radiusX
	if radiusY < radius {
		radius = radiusY
	}
	if radius < 4 {
		radius = 4
	}

	// Center in dot coordinates
	centerDX := float64(dotsWidth) / 2.0
	centerDY := float64(dotsHeight) / 2.0

	// Build segment angle ranges
	segments := make([]pieSegment, len(sortedData))
	currentAngle := -90.0 // Start from top (12 o'clock)
	for i, d := range sortedData {
		percentage := d.Value / total
		sweepAngle := percentage * 360.0

		segments[i] = pieSegment{
			startAngle: currentAngle,
			endAngle:   currentAngle + sweepAngle,
			color:      d.Color,
			label:      d.Label,
			value:      d.Value,
		}
		currentAngle += sweepAngle
	}

	// Create dot buffer: stores segment index for each dot (-1 = outside)
	dotBuffer := make([][]int, dotsHeight)
	for dy := 0; dy < dotsHeight; dy++ {
		dotBuffer[dy] = make([]int, dotsWidth)
		for dx := 0; dx < dotsWidth; dx++ {
			dotBuffer[dy][dx] = -1 // Outside circle
		}
	}

	// Fill the dot buffer
	radiusF := float64(radius)
	for dy := 0; dy < dotsHeight; dy++ {
		for dx := 0; dx < dotsWidth; dx++ {
			// Convert to centered coordinates
			fx := float64(dx) + 0.5 - centerDX
			fy := float64(dy) + 0.5 - centerDY

			// Check if inside circle
			dist := math.Sqrt(fx*fx + fy*fy)

			if dist <= radiusF {
				// Calculate angle (-180 to 180, 0 = right, 90 = down)
				angle := math.Atan2(fy, fx) * 180.0 / math.Pi

				// Find which segment this angle belongs to
				for segIdx, seg := range segments {
					if isAngleInSegment(angle, seg.startAngle, seg.endAngle) {
						dotBuffer[dy][dx] = segIdx
						break
					}
				}
			}
		}
	}

	// Render dot buffer to screen using braille characters
	chartStartX := x
	chartStartY := y + 1

	// For each character cell
	for charY := 0; charY < chartHeight; charY++ {
		for charX := 0; charX < chartAreaWidth; charX++ {
			screenX := chartStartX + charX
			screenY := chartStartY + charY

			if screenX < x || screenX >= x+chartAreaWidth || screenY <= y || screenY >= y+height {
				continue
			}

			// Determine which dots are filled and find dominant color
			dotStartX := charX * 2
			dotStartY := charY * 4

			// Count colors in this cell and build braille pattern
			colorCounts := make(map[int]int)
			braillePattern := 0

			for row := 0; row < 4; row++ {
				for col := 0; col < 2; col++ {
					dotX := dotStartX + col
					dotY := dotStartY + row

					if dotY < dotsHeight && dotX < dotsWidth {
						segIdx := dotBuffer[dotY][dotX]
						if segIdx >= 0 {
							braillePattern |= brailleDotBits[row][col]
							colorCounts[segIdx]++
						}
					}
				}
			}

			if braillePattern == 0 {
				continue // No dots in this cell
			}

			// Find dominant color (most dots)
			dominantSeg := -1
			maxCount := 0
			for segIdx, count := range colorCounts {
				if count > maxCount {
					maxCount = count
					dominantSeg = segIdx
				}
			}

			if dominantSeg >= 0 {
				char := rune(brailleBase + braillePattern)
				style := tcell.StyleDefault.Foreground(segments[dominantSeg].color)
				screen.SetContent(screenX, screenY, char, nil, style)
			}
		}
	}

	// Draw legend on the right side
	if legendWidth > 0 && len(sortedData) > 0 {
		legendX := x + chartAreaWidth + 1
		legendY := y + 1

		for i, d := range sortedData {
			if legendY+i >= y+height || i >= 10 {
				break
			}

			percentage := d.Value / total * 100

			// Color indicator block
			style := tcell.StyleDefault.Foreground(d.Color)
			screen.SetContent(legendX, legendY+i, '█', nil, style)

			// Label and percentage
			label := fmt.Sprintf(" %-7s %5.1f%%", truncateString(d.Label, 7), percentage)
			textStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite)
			for j, r := range label {
				if legendX+1+j < x+width {
					screen.SetContent(legendX+1+j, legendY+i, r, nil, textStyle)
				}
			}
		}

		// Draw total at bottom of legend
		totalY := legendY + len(sortedData) + 1
		if totalY < y+height {
			totalStr := fmt.Sprintf("$%.0f", total)
			totalStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
			for j, r := range totalStr {
				if legendX+j < x+width {
					screen.SetContent(legendX+j, totalY, r, nil, totalStyle)
				}
			}
		}
	}
}

// isAngleInSegment checks if an angle falls within a segment's range
func isAngleInSegment(angle, start, end float64) bool {
	// Normalize all angles to [0, 360)
	normalize := func(a float64) float64 {
		for a < 0 {
			a += 360
		}
		for a >= 360 {
			a -= 360
		}
		return a
	}

	angle = normalize(angle)
	start = normalize(start)
	end = normalize(end)

	if start <= end {
		return angle >= start && angle < end
	}
	// Segment wraps around 0°
	return angle >= start || angle < end
}

// truncateString truncates a string to the given length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-2] + ".."
}

// CreatePieChartView creates a pie chart as a text view (alternative for simpler display)
func CreatePieChartView(title string, data map[string]float64, colors map[string]string) *tview.TextView {
	view := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	view.SetBorder(true).SetTitle(" " + title + " ")

	var lines []string
	total := 0.0
	for _, v := range data {
		total += v
	}

	// Sort by value
	type kv struct {
		Key   string
		Value float64
	}
	var sorted []kv
	for k, v := range data {
		sorted = append(sorted, kv{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	// ASCII bar chart style
	maxBarLen := 20
	for _, item := range sorted {
		percentage := item.Value / total * 100
		barLen := int(percentage / 100 * float64(maxBarLen))
		if barLen < 1 && item.Value > 0 {
			barLen = 1
		}

		color := "white"
		if c, ok := colors[item.Key]; ok {
			color = c
		}

		bar := strings.Repeat("█", barLen) + strings.Repeat("░", maxBarLen-barLen)
		line := fmt.Sprintf("[%s]%s[white] %-12s $%12.2f (%5.1f%%)",
			color, bar, truncateString(item.Key, 12), item.Value, percentage)
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("[yellow]Total: $%.2f[white]", total))

	view.SetText(strings.Join(lines, "\n"))
	return view
}
