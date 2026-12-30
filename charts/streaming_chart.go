package charts

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/berkormanli/emir-go/tui"
)

// StreamingChartOptions configures a thread-safe StreamingChart ring buffer.
type StreamingChartOptions struct {
	Title     string
	MaxPoints int
	Color     *int
	ShowStats *bool
}

// StreamingChart plots live time-series data safely across goroutines.
type StreamingChart struct {
	tui.BaseComponent
	mu      sync.Mutex
	values  []float64
	options StreamingChartOptions
	theme   *tui.ThemeManager
}

// NewStreamingChart creates a StreamingChart with a bounded ring buffer.
func NewStreamingChart(id string, opts ...StreamingChartOptions) *StreamingChart {
	var cfg StreamingChartOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.MaxPoints <= 0 {
		cfg.MaxPoints = 60
	}
	sc := &StreamingChart{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 50, Height: 10}),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	sc.SetFocusable(false)
	return sc
}

// Push appends a sample to the ring buffer (thread-safe).
func (s *StreamingChart) Push(v float64) {
	s.mu.Lock()
	s.values = append(s.values, v)
	if len(s.values) > s.options.MaxPoints {
		s.values = s.values[len(s.values)-s.options.MaxPoints:]
	}
	s.MarkDirty()
	s.mu.Unlock()
}

// Values returns a snapshot copy of buffered samples.
func (s *StreamingChart) Values() []float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.values)
}

// Clear empties the ring buffer.
func (s *StreamingChart) Clear() {
	s.mu.Lock()
	s.values = nil
	s.MarkDirty()
	s.mu.Unlock()
}

func (s *StreamingChart) IsDirty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.BaseComponent.IsDirty()
}

func (s *StreamingChart) Render() string {
	s.mu.Lock()
	vals := slices.Clone(s.values)
	s.MarkClean()
	s.mu.Unlock()

	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	var lines []string
	if s.options.Title != "" {
		lines = append(lines, tui.Bold()+tui.Fit(s.options.Title, w)+tui.Reset())
	}
	showStats := boolOpt(s.options.ShowStats, true)
	plotH := h - len(lines)
	if showStats {
		plotH--
	}
	plotH = max(1, plotH)
	axisW := 6
	plotW := max(1, w-axisW)

	caps := s.theme.ColorCapabilities()
	uni := s.theme.UnicodeEnabled()
	col := s.theme.CurrentTheme().Colors.Success
	if s.options.Color != nil {
		col = *s.options.Color
	}

	lo, hi := dataRange(vals, nil, nil)
	span := hi - lo
	visible := vals
	if len(visible) > plotW {
		visible = visible[len(visible)-plotW:]
	}

	for r := 0; r < plotH; r++ {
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
		var row strings.Builder
		row.WriteString(tui.PadStart(tick, axisW-1) + sep)
		padLeft := plotW - len(visible)
		if padLeft > 0 {
			row.WriteString(strings.Repeat(" ", padLeft))
		}
		rowBottom := float64(plotH - 1 - r)
		for _, v := range visible {
			level := ((v - lo) / span) * float64(plotH)
			cell := " "
			if level >= rowBottom+1 {
				cell = "█"
				if !uni {
					cell = "#"
				}
			} else if level > rowBottom {
				if uni {
					frac := int(math.Round((level - rowBottom) * 8))
					if frac > 0 && frac < len(eighthsV) {
						cell = eighthsV[frac]
					}
				} else if level-rowBottom >= 0.5 {
					cell = "#"
				}
			}
			if cell != " " && caps > 0 {
				row.WriteString(tui.SetForegroundColor(col) + cell + tui.Reset())
			} else {
				row.WriteString(cell)
			}
		}
		lines = append(lines, row.String())
	}

	if showStats && len(lines) < h {
		if len(vals) == 0 {
			lines = append(lines, tui.Fit("no samples", w))
		} else {
			sum := 0.0
			for _, v := range vals {
				sum += v
			}
			avg := sum / float64(len(vals))
			latest := vals[len(vals)-1]
			stat := fmt.Sprintf("min %s  max %s  avg %s  now %s", formatNumber(lo), formatNumber(hi), formatNumber(avg), formatNumber(latest))
			lines = append(lines, tui.Fit(stat, w))
		}
	}

	return tui.FitFrame(lines, w, h)
}
