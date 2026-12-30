package charts

import (
	"math"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// LineChartOptions configures a LineChart component.
type LineChartOptions struct {
	ChartOptions
	Markers []string
}

// LineChart plots one or more series of DataPoints with axes and legend.
type LineChart struct {
	tui.BaseComponent
	data    []DataPoint
	options LineChartOptions
	theme   *tui.ThemeManager
}

// NewLineChart creates a LineChart component.
func NewLineChart(id string, data []DataPoint, opts ...LineChartOptions) *LineChart {
	var cfg LineChartOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	lc := &LineChart{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 14}),
		data:          slices.Clone(data),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	lc.SetFocusable(false)
	return lc
}

func (l *LineChart) SetData(data []DataPoint) {
	l.data = slices.Clone(data)
	l.MarkDirty()
}

func (l *LineChart) Render() string {
	defer l.MarkClean()
	sz := l.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	var header []string
	if l.options.Title != "" {
		header = append(header, tui.Bold()+tui.Fit(l.options.Title, w)+tui.Reset())
	}

	// Partition points by series preserving insertion order.
	var seriesOrder []string
	seriesMap := make(map[string][]DataPoint)
	var allVals []float64
	for _, d := range l.data {
		name := d.Series
		if name == "" {
			name = "Series 1"
		}
		if _, exists := seriesMap[name]; !exists {
			seriesOrder = append(seriesOrder, name)
		}
		seriesMap[name] = append(seriesMap[name], d)
		allVals = append(allVals, d.Value)
	}

	availH := h - len(header)
	if l.options.ShowLegend && len(seriesOrder) > 0 {
		availH--
	}
	if availH <= 1 || len(allVals) == 0 {
		return tui.FitFrame(header, w, h)
	}

	caps := l.theme.ColorCapabilities()
	uni := l.theme.UnicodeEnabled()
	axisW := 0
	if boolOpt(l.options.ShowAxes, true) {
		axisW = 7
	}
	plotH := max(1, availH-1) // reserve 1 row for X labels
	plotW := max(1, w-axisW)
	lo, hi := dataRange(allVals, l.options.Min, l.options.Max)
	span := hi - lo

	// Allocate cell grid.
	grid := make([][]string, plotH)
	gridCol := make([][]int, plotH)
	for r := 0; r < plotH; r++ {
		grid[r] = make([]string, plotW)
		gridCol[r] = make([]int, plotW)
		for c := 0; c < plotW; c++ {
			if boolOpt(l.options.ShowGrid, true) && r%2 == 0 && c%2 == 0 {
				if uni {
					grid[r][c] = "·"
				} else {
					grid[r][c] = "."
				}
				gridCol[r][c] = -2 // grid dim
			} else {
				grid[r][c] = " "
				gridCol[r][c] = -1
			}
		}
	}

	markers := l.options.Markers
	if len(markers) == 0 {
		if uni {
			markers = []string{"●", "◆", "▲", "■"}
		} else {
			markers = []string{"*", "+", "o", "x"}
		}
	}

	for sIdx, name := range seriesOrder {
		pts := seriesMap[name]
		col := seriesColor(sIdx, pts[0].Color)
		marker := markers[sIdx%len(markers)]
		prevX, prevY := -1, -1
		for i, p := range pts {
			x := 0
			if len(pts) > 1 {
				x = int(math.Round(float64(i) / float64(len(pts)-1) * float64(plotW-1)))
			}
			y := plotH - 1 - int(math.Round((p.Value-lo)/span*float64(plotH-1)))
			if y < 0 {
				y = 0
			}
			if y >= plotH {
				y = plotH - 1
			}
			// Connect from previous point with simple Bresenham line.
			if prevX >= 0 {
				plotLine(grid, gridCol, prevX, prevY, x, y, col, uni)
			}
			grid[y][x] = marker
			gridCol[y][x] = col
			prevX, prevY = x, y
		}
	}

	lines := append([]string(nil), header...)
	for r := 0; r < plotH; r++ {
		var row strings.Builder
		if axisW > 0 {
			tick := ""
			if r == 0 {
				tick = formatNumber(hi)
			} else if r == plotH-1 {
				tick = formatNumber(lo)
			} else if r == plotH/2 {
				tick = formatNumber((hi + lo) / 2)
			}
			sep := "│"
			if !uni {
				sep = "|"
			}
			row.WriteString(tui.PadStart(tick, axisW-1) + sep)
		}
		for c := 0; c < plotW; c++ {
			ch := grid[r][c]
			cg := gridCol[r][c]
			if caps > 0 && cg >= 0 {
				row.WriteString(tui.SetForegroundColor(cg) + ch + tui.Reset())
			} else if caps > 0 && cg == -2 {
				row.WriteString(tui.Dim() + ch + tui.Reset())
			} else {
				row.WriteString(ch)
			}
		}
		lines = append(lines, row.String())
	}

	// X axis baseline.
	if axisW > 0 {
		hch, corner := "─", "└"
		if !uni {
			hch, corner = "-", "+"
		}
		lines = append(lines, strings.Repeat(" ", axisW-1)+corner+strings.Repeat(hch, plotW))
	} else {
		lines = append(lines, strings.Repeat(" ", plotW))
	}

	if l.options.ShowLegend && len(seriesOrder) > 0 {
		var parts []string
		for i, name := range seriesOrder {
			m := markers[i%len(markers)]
			col := seriesColor(i, seriesMap[name][0].Color)
			if caps > 0 {
				parts = append(parts, tui.SetForegroundColor(col)+m+tui.Reset()+" "+name)
			} else {
				parts = append(parts, m+" "+name)
			}
		}
		lines = append(lines, tui.Fit(strings.Join(parts, "  "), w))
	}

	return tui.FitFrame(lines, w, h)
}

func plotLine(grid [][]string, gridCol [][]int, x0, y0, x1, y1, col int, uni bool) {
	ch := "·"
	if !uni {
		ch = "-"
	}
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx, sy := 1, 1
	if x0 >= x1 {
		sx = -1
	}
	if y0 >= y1 {
		sy = -1
	}
	err := dx - dy
	for {
		if y0 >= 0 && y0 < len(grid) && x0 >= 0 && x0 < len(grid[0]) && gridCol[y0][x0] < 0 {
			grid[y0][x0] = ch
			gridCol[y0][x0] = col
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}
