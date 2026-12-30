// Package charts provides terminal data visualization components built on
// emir-go's tui package, with exact Width × Height framing and ASCII fallback.
package charts

import (
	"fmt"
	"math"
)

// DataPoint represents a labeled scalar value for Bar, Line, and Area charts.
type DataPoint struct {
	Label  string
	Value  float64
	Series string
	Color  *int
}

// XYPoint represents a 2D coordinate for ScatterChart.
type XYPoint struct {
	X      float64
	Y      float64
	Series string
	Color  *int
}

// ChartOptions holds shared options across chart components.
type ChartOptions struct {
	Title      string
	ShowLegend bool
	ShowAxes   *bool
	ShowGrid   *bool
	Min        *float64
	Max        *float64
}

var defaultSeriesColors = []int{4, 2, 3, 5, 6, 1, 12, 10}

func seriesColor(idx int, override *int) int {
	if override != nil {
		return *override
	}
	return defaultSeriesColors[idx%len(defaultSeriesColors)]
}

func boolOpt(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func formatNumber(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1000000:
		return fmt.Sprintf("%.1fM", v/1000000)
	case abs >= 1000:
		return fmt.Sprintf("%.1fk", v/1000)
	case v == math.Trunc(v):
		return fmt.Sprintf("%.0f", v)
	default:
		return fmt.Sprintf("%.1f", v)
	}
}

func dataRange(vals []float64, minOverride, maxOverride *float64) (lo, hi float64) {
	if len(vals) == 0 {
		lo, hi = 0, 1
	} else {
		lo, hi = vals[0], vals[0]
		for _, v := range vals[1:] {
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if minOverride != nil {
		lo = *minOverride
	}
	if maxOverride != nil {
		hi = *maxOverride
	}
	if hi <= lo {
		hi = lo + 1
	}
	return lo, hi
}
