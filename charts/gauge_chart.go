package charts

import (
	"fmt"
	"math"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// GaugeZone assigns a color to a value interval on a GaugeChart.
type GaugeZone struct {
	From  float64
	To    float64
	Color int
}

// GaugeOptions configures a GaugeChart component.
type GaugeOptions struct {
	Label       string
	Unit        string
	Min         float64
	Max         float64
	Value       float64
	Orientation string // "horizontal" (default) or "vertical"
	Zones       []GaugeZone
}

// GaugeChart renders a single metric between Min and Max with zone coloring.
type GaugeChart struct {
	tui.BaseComponent
	options GaugeOptions
	value   float64
	theme   *tui.ThemeManager
}

// NewGaugeChart creates a GaugeChart component.
func NewGaugeChart(id string, opts ...GaugeOptions) *GaugeChart {
	var cfg GaugeOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Max <= cfg.Min {
		cfg.Max = cfg.Min + 100
	}
	if cfg.Orientation == "" {
		cfg.Orientation = "horizontal"
	}
	if len(cfg.Zones) == 0 {
		span := cfg.Max - cfg.Min
		cfg.Zones = []GaugeZone{
			{From: cfg.Min, To: cfg.Min + span*0.6, Color: 2},
			{From: cfg.Min + span*0.6, To: cfg.Min + span*0.85, Color: 3},
			{From: cfg.Min + span*0.85, To: cfg.Max, Color: 1},
		}
	}
	gc := &GaugeChart{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 32, Height: 4}),
		options:       cfg,
		value:         cfg.Value,
		theme:         tui.DefaultThemeManager(),
	}
	gc.SetFocusable(false)
	return gc
}

func (g *GaugeChart) SetValue(v float64) {
	if v < g.options.Min {
		v = g.options.Min
	}
	if v > g.options.Max {
		v = g.options.Max
	}
	g.value = v
	g.MarkDirty()
}

func (g *GaugeChart) Value() float64 { return g.value }

func (g *GaugeChart) zoneColor(v float64) int {
	for _, z := range g.options.Zones {
		if v >= z.From && v <= z.To {
			return z.Color
		}
	}
	return 2
}

func (g *GaugeChart) Render() string {
	defer g.MarkClean()
	sz := g.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := g.theme.ColorCapabilities()
	uni := g.theme.UnicodeEnabled()
	ratio := clamp01((g.value - g.options.Min) / (g.options.Max - g.options.Min))
	col := g.zoneColor(g.value)

	if g.options.Orientation == "vertical" {
		barW := max(1, min(6, w-2))
		barH := max(1, h-2)
		var lines []string
		if g.options.Label != "" {
			lines = append(lines, tui.Fit(g.options.Label, w))
		}
		for r := 0; r < barH; r++ {
			threshold := float64(barH-1-r) / float64(barH)
			ch := "░"
			filled := ratio > threshold
			if !uni {
				ch = "-"
				if filled {
					ch = "#"
				}
			} else if filled {
				ch = "█"
			}
			bar := strings.Repeat(ch, barW)
			if caps > 0 && filled {
				bar = tui.SetForegroundColor(col) + bar + tui.Reset()
			}
			lines = append(lines, tui.Fit(bar, w))
		}
		lines = append(lines, tui.Fit(fmt.Sprintf("%s%s", formatNumber(g.value), g.options.Unit), w))
		return tui.FitFrame(lines, w, h)
	}

	var lines []string
	valText := fmt.Sprintf("%s%s (%.0f%%)", formatNumber(g.value), g.options.Unit, ratio*100)
	if g.options.Label != "" {
		lines = append(lines, tui.Bold()+tui.Fit(g.options.Label, w)+tui.Reset())
	}

	barW := max(1, w-2)
	var bar strings.Builder
	full := int(ratio * float64(barW))
	rem := int(math.Round((ratio*float64(barW) - float64(full)) * 8))
	fillStr := "█"
	emptyStr := "░"
	if !uni {
		fillStr = "#"
		emptyStr = "-"
	}
	bar.WriteString("[")
	filledPart := strings.Repeat(fillStr, full)
	if uni && rem > 0 && full < barW {
		if rem >= 8 {
			filledPart += "█"
		} else {
			filledPart += eighthsH[rem]
		}
		full++
	}
	if caps > 0 && filledPart != "" {
		bar.WriteString(tui.SetForegroundColor(col) + filledPart + tui.Reset())
	} else {
		bar.WriteString(filledPart)
	}
	if barW > full {
		bar.WriteString(strings.Repeat(emptyStr, barW-full))
	}
	bar.WriteString("]")
	lines = append(lines, bar.String())

	if h >= len(lines)+1 {
		lines = append(lines, tui.Fit(valText, w))
	}
	return tui.FitFrame(lines, w, h)
}
