package ui

import (
	"math"
	"strings"
)

const (
	barWidth = 2
	barGap   = 1
	// barRows is the height when there is room; minBarRows is the least worth showing.
	barRows    = 4
	minBarRows = 2
)

var blocks = []rune(" ▁▂▃▄▅▆▇█")

// barCount returns how many bars fit in a width.
func barCount(width int) int { return max((width+barGap)/(barWidth+barGap), 0) }

// renderBars draws levels from 0 to 1 as lines of text, top row first.
func renderBars(levels []float64, rows int) []string {
	lines := make([]string, rows)
	for row := range lines {
		base := (rows - 1 - row) * 8 // eighths of a cell below this row
		var b strings.Builder
		for i, l := range levels {
			if i > 0 {
				b.WriteString(strings.Repeat(" ", barGap))
			}
			eighths := int(math.Round(l * float64(rows*8)))
			if row == rows-1 {
				eighths = max(eighths, 1) // keep a baseline when silent
			}
			block := blocks[min(max(eighths-base, 0), 8)]
			b.WriteString(strings.Repeat(string(block), barWidth))
		}
		lines[row] = b.String()
	}
	return lines
}
