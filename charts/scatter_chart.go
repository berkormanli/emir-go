package charts

import (
	"math"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// ScatterChartOptions configures a ScatterChart component.
type ScatterChartOptions struct {
	ChartOptions
	Symbols []string
}

// ScatterChart plots 2D XYPoints scaled to the terminal viewport.
type ScatterChart struct {
	tui.BaseComponent
	data    []XYPoint
	options ScatterChartOptions
	theme   *tui.ThemeManager
}

// NewScatterChart creates a ScatterChart component.
func NewScatterChart(id string, data []XYPoint, opts ...ScatterChartOptions) *ScatterChart {
	var cfg ScatterChartOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	sc := &ScatterChart{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 50, Height: 14}),
		data:          slices.Clone(data),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	sc.SetFocusable(false)
	return sc
}

func (s *ScatterChart) SetData(data []XYPoint) {
	s.data = slices.Clone(data)
	s.MarkDirty()
}

func (s *ScatterChart) Render() string {
	defer s.MarkClean()
	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	var lines []string
	if s.options.Title != "" {
		lines = append(lines, tui.Bold()+tui.Fit(s.options.Title, w)+tui.Reset())
	}
	if len(s.data) == 0 {
		return tui.FitFrame(lines, w, h)
	}

	caps := s.theme.ColorCapabilities()
	uni := s.theme.UnicodeEnabled()
	axisW := 0
	if boolOpt(s.options.ShowAxes, true) {
		axisW = 7
	}
	plotH := max(1, h-len(lines)-1)
	plotW := max(1, w-axisW)

	xs := make([]float64, len(s.data))
	ys := make([]float64, len(s.data))
	seriesIdx := make(map[string]int)
	var seriesOrder []string
	for i, p := range s.data {
		xs[i] = p.X
		ys[i] = p.Y
		name := p.Series
		if name == "" {
			name = "Series 1"
		}
		if _, ok := seriesIdx[name]; !ok {
			seriesIdx[name] = len(seriesOrder)
			seriesOrder = append(seriesOrder, name)
		}
	}
	minX, maxX := dataRange(xs, nil, nil)
	minY, maxY := dataRange(ys, s.options.Min, s.options.Max)

	grid := make([][]string, plotH)
	gridCol := make([][]int, plotH)
	for r := 0; r < plotH; r++ {
		grid[r] = make([]string, plotW)
		gridCol[r] = make([]int, plotW)
		for c := 0; c < plotW; c++ {
			grid[r][c] = " "
			gridCol[r][c] = -1
		}
	}

	symbols := s.options.Symbols
	if len(symbols) == 0 {
		if uni {
			symbols = []string{"●", "◆", "▲", "■", "○"}
		} else {
			symbols = []string{"*", "+", "o", "x", "#"}
		}
	}

	for _, p := range s.data {
		name := p.Series
		if name == "" {
			name = "Series 1"
		}
		si := seriesIdx[name]
		cx := int(math.Round((p.X - minX) / (maxX - minX) * float64(plotW-1)))
		cy := plotH - 1 - int(math.Round((p.Y-minY)/(maxY-minY)*float64(plotH-1)))
		cx = max(0, min(plotW-1, cx))
		cy = max(0, min(plotH-1, cy))
		grid[cy][cx] = symbols[si%len(symbols)]
		gridCol[cy][cx] = seriesColor(si, p.Color)
	}

	for r := 0; r < plotH; r++ {
		var row strings.Builder
		if axisW > 0 {
			tick := ""
			if r == 0 {
				tick = formatNumber(maxY)
			} else if r == plotH-1 {
				tick = formatNumber(minY)
			}
			sep := "│"
			if !uni {
				sep = "|"
			}
			row.WriteString(tui.PadStart(tick, axisW-1) + sep)
		}
		for c := 0; c < plotW; c++ {
			ch := grid[r][c]
			if caps > 0 && gridCol[r][c] >= 0 {
				row.WriteString(tui.SetForegroundColor(gridCol[r][c]) + ch + tui.Reset())
			} else {
				row.WriteString(ch)
			}
		}
		lines = append(lines, row.String())
	}

	hch, corner := "─", "└"
	if !uni {
		hch, corner = "-", "+"
	}
	if axisW > 0 {
		lines = append(lines, strings.Repeat(" ", axisW-1)+corner+strings.Repeat(hch, plotW))
	} else {
		lines = append(lines, strings.Repeat(hch, plotW))
	}
	return tui.FitFrame(lines, w, h)
}
