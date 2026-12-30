package charts

import (
	"math"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// BarOrientation controls vertical or horizontal bar direction.
type BarOrientation string

const (
	BarVertical   BarOrientation = "vertical"
	BarHorizontal BarOrientation = "horizontal"
)

// BarStyle selects block, eighth-block unicode, or ASCII rendering.
type BarStyle string

const (
	BarBlock   BarStyle = "block"
	BarUnicode BarStyle = "unicode"
	BarASCII   BarStyle = "ascii"
)

// BarChartOptions configures a BarChart component.
type BarChartOptions struct {
	ChartOptions
	Orientation BarOrientation
	Style       BarStyle
	ShowValues  bool
	BarGap      int
}

var (
	eighthsV = []string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	eighthsH = []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"}
)

// BarChart renders vertical or horizontal bar charts.
type BarChart struct {
	tui.BaseComponent
	data    []DataPoint
	options BarChartOptions
	theme   *tui.ThemeManager
}

// NewBarChart creates a BarChart component.
func NewBarChart(id string, data []DataPoint, opts ...BarChartOptions) *BarChart {
	var cfg BarChartOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Orientation == "" {
		cfg.Orientation = BarVertical
	}
	if cfg.Style == "" {
		cfg.Style = BarUnicode
	}
	if cfg.BarGap <= 0 {
		cfg.BarGap = 1
	}
	bc := &BarChart{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 50, Height: 12}),
		data:          slices.Clone(data),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	bc.SetFocusable(false)
	return bc
}

func (b *BarChart) SetData(data []DataPoint) {
	b.data = slices.Clone(data)
	b.MarkDirty()
}

func (b *BarChart) Render() string {
	defer b.MarkClean()
	sz := b.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	var lines []string
	if b.options.Title != "" {
		lines = append(lines, tui.Bold()+tui.Fit(b.options.Title, w)+tui.Reset())
	}
	availH := h - len(lines)
	if availH <= 0 || len(b.data) == 0 {
		return tui.FitFrame(lines, w, h)
	}

	caps := b.theme.ColorCapabilities()
	uni := b.theme.UnicodeEnabled() && b.options.Style != BarASCII

	vals := make([]float64, len(b.data))
	for i, d := range b.data {
		vals[i] = d.Value
	}
	lo := 0.0
	_, hi := dataRange(vals, b.options.Min, b.options.Max)
	if b.options.Min != nil {
		lo = *b.options.Min
	}
	if hi <= lo {
		hi = lo + 1
	}

	if b.options.Orientation == BarHorizontal {
		labelW := 0
		for _, d := range b.data {
			if l := tui.VisibleLength(d.Label); l > labelW {
				labelW = l
			}
		}
		labelW = min(labelW, max(4, w/3))
		valW := 0
		if b.options.ShowValues {
			valW = 7
		}
		barMax := max(1, w-labelW-valW-1)

		for r := 0; r < availH && r < len(b.data); r++ {
			d := b.data[r]
			ratio := clamp01((d.Value - lo) / (hi - lo))
			col := seriesColor(r, d.Color)
			var bar string
			if uni && b.options.Style == BarUnicode {
				full := int(ratio * float64(barMax))
				rem := int(math.Round((ratio*float64(barMax) - float64(full)) * 8))
				bar = strings.Repeat("█", full)
				if rem > 0 && full < barMax {
					if rem >= 8 {
						bar += "█"
					} else {
						bar += eighthsH[rem]
					}
				}
			} else {
				ch := "█"
				if !uni {
					ch = "="
				}
				bar = strings.Repeat(ch, int(math.Round(ratio*float64(barMax))))
			}
			if caps > 0 && bar != "" {
				bar = tui.SetForegroundColor(col) + bar + tui.Reset()
			}
			row := tui.Fit(d.Label, labelW) + " " + tui.Fit(bar, barMax)
			if b.options.ShowValues {
				row += " " + formatNumber(d.Value)
			}
			lines = append(lines, row)
		}
		return tui.FitFrame(lines, w, h)
	}

	// Vertical orientation.
	labelRows := 1
	plotH := max(1, availH-labelRows)
	axisW := 0
	if boolOpt(b.options.ShowAxes, true) {
		axisW = 6
	}
	plotW := max(1, w-axisW)
	n := len(b.data)
	gap := b.options.BarGap
	barW := max(1, (plotW-gap*(n-1))/max(1, n))

	for r := 0; r < plotH; r++ {
		var row strings.Builder
		if axisW > 0 {
			tick := ""
			if r == 0 {
				tick = formatNumber(hi)
			} else if r == plotH-1 {
				tick = formatNumber(lo)
			}
			sep := "│"
			if !uni {
				sep = "|"
			}
			row.WriteString(tui.PadStart(tick, axisW-1) + sep)
		}
		for i, d := range b.data {
			if i > 0 {
				row.WriteString(strings.Repeat(" ", gap))
			}
			ratio := clamp01((d.Value - lo) / (hi - lo))
			level := ratio * float64(plotH)
			rowBottom := float64(plotH - 1 - r)
			col := seriesColor(i, d.Color)
			cell := " "
			if level >= rowBottom+1 {
				cell = "█"
				if !uni {
					cell = "#"
				}
			} else if level > rowBottom {
				if uni && b.options.Style == BarUnicode {
					frac := int(math.Round((level - rowBottom) * 8))
					if frac > 0 && frac < len(eighthsV) {
						cell = eighthsV[frac]
					}
				} else if level-rowBottom >= 0.5 {
					cell = "█"
					if !uni {
						cell = "#"
					}
				}
			}
			seg := strings.Repeat(cell, barW)
			if cell != " " && caps > 0 {
				seg = tui.SetForegroundColor(col) + seg + tui.Reset()
			}
			row.WriteString(seg)
		}
		lines = append(lines, row.String())
	}

	var lblRow strings.Builder
	lblRow.WriteString(strings.Repeat(" ", axisW))
	for i, d := range b.data {
		if i > 0 {
			lblRow.WriteString(strings.Repeat(" ", gap))
		}
		lblRow.WriteString(tui.Fit(d.Label, barW))
	}
	lines = append(lines, lblRow.String())

	return tui.FitFrame(lines, w, h)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
