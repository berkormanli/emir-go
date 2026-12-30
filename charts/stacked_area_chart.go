package charts

import (
	"math"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// StackedAreaSeries represents one series layer in a StackedAreaChart.
type StackedAreaSeries struct {
	Name   string
	Values []float64
	Color  *int
}

// StackedAreaOptions configures a StackedAreaChart.
type StackedAreaOptions struct {
	Title      string
	ShowLegend *bool
}

// StackedAreaChart renders cumulative stacked series bands with a legend.
type StackedAreaChart struct {
	tui.BaseComponent
	series  []StackedAreaSeries
	options StackedAreaOptions
	theme   *tui.ThemeManager
}

// NewStackedAreaChart creates a StackedAreaChart component.
func NewStackedAreaChart(id string, series []StackedAreaSeries, opts ...StackedAreaOptions) *StackedAreaChart {
	var cfg StackedAreaOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	sc := &StackedAreaChart{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 50, Height: 12}),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	sc.SetFocusable(false)
	sc.SetSeries(series)
	return sc
}

func (s *StackedAreaChart) SetSeries(series []StackedAreaSeries) {
	cp := make([]StackedAreaSeries, len(series))
	for i, sr := range series {
		cp[i] = StackedAreaSeries{
			Name:   sr.Name,
			Values: slices.Clone(sr.Values),
			Color:  sr.Color,
		}
	}
	s.series = cp
	s.MarkDirty()
}

func (s *StackedAreaChart) Render() string {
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
	if len(s.series) == 0 {
		return tui.FitFrame(lines, w, h)
	}

	showLegend := boolOpt(s.options.ShowLegend, true)
	plotH := h - len(lines)
	if showLegend {
		plotH--
	}
	plotH = max(1, plotH)
	axisW := 6
	plotW := max(1, w-axisW)

	maxLen := 0
	for _, sr := range s.series {
		if len(sr.Values) > maxLen {
			maxLen = len(sr.Values)
		}
	}
	if maxLen == 0 {
		return tui.FitFrame(lines, w, h)
	}

	// Build cumulative matrix [series][x].
	cum := make([][]float64, len(s.series))
	maxTotal := 1.0
	for i, sr := range s.series {
		cum[i] = make([]float64, maxLen)
		for x := 0; x < maxLen; x++ {
			v := 0.0
			if x < len(sr.Values) && sr.Values[x] > 0 {
				v = sr.Values[x]
			}
			if i > 0 {
				cum[i][x] = cum[i-1][x] + v
			} else {
				cum[i][x] = v
			}
			if cum[i][x] > maxTotal {
				maxTotal = cum[i][x]
			}
		}
	}

	caps := s.theme.ColorCapabilities()
	uni := s.theme.UnicodeEnabled()
	fills := []string{"█", "▓", "▒", "░"}
	if !uni {
		fills = []string{"#", "=", "+", "."}
	}

	for r := 0; r < plotH; r++ {
		valAtRow := (float64(plotH-r) / float64(plotH)) * maxTotal
		tick := ""
		if r == 0 {
			tick = formatNumber(maxTotal)
		} else if r == plotH-1 {
			tick = "0"
		}
		sep := "│"
		if !uni {
			sep = "|"
		}
		var row strings.Builder
		row.WriteString(tui.PadStart(tick, axisW-1) + sep)
		for c := 0; c < plotW; c++ {
			xi := 0
			if maxLen > 1 {
				xi = int(math.Round(float64(c) / float64(plotW-1) * float64(maxLen-1)))
			}
			hit := -1
			for si := range s.series {
				if cum[si][xi] >= valAtRow {
					hit = si
					break
				}
			}
			if hit < 0 {
				row.WriteByte(' ')
				continue
			}
			g := fills[hit%len(fills)]
			col := seriesColor(hit, s.series[hit].Color)
			if caps > 0 {
				row.WriteString(tui.SetForegroundColor(col) + g + tui.Reset())
			} else {
				row.WriteString(g)
			}
		}
		lines = append(lines, row.String())
	}

	if showLegend && len(lines) < h {
		var parts []string
		for i, sr := range s.series {
			g := fills[i%len(fills)]
			col := seriesColor(i, sr.Color)
			if caps > 0 {
				parts = append(parts, tui.SetForegroundColor(col)+g+tui.Reset()+" "+sr.Name)
			} else {
				parts = append(parts, g+" "+sr.Name)
			}
		}
		lines = append(lines, tui.Fit(strings.Join(parts, "  "), w))
	}

	return tui.FitFrame(lines, w, h)
}
