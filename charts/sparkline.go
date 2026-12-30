package charts

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// SparklineStyle selects the glyph style for Sparkline.
type SparklineStyle string

const (
	SparkBar   SparklineStyle = "bar"
	SparkASCII SparklineStyle = "ascii"
)

// SparklineOptions configures a Sparkline component.
type SparklineOptions struct {
	Style    SparklineStyle
	Color    *int
	ShowMin  bool
	ShowMax  bool
	ShowLast bool
	Prefix   string
	Suffix   string
}

var (
	sparkUnicode = []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	sparkASCII   = []string{"_", ".", "-", "~", "+", "*", "#", "@"}
)

// Sparkline renders a compact inline trend chart.
type Sparkline struct {
	tui.BaseComponent
	data    []float64
	options SparklineOptions
	theme   *tui.ThemeManager
}

// NewSparkline creates a Sparkline sized to width×1.
func NewSparkline(id string, data []float64, width int, opts ...SparklineOptions) *Sparkline {
	var cfg SparklineOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Style == "" {
		cfg.Style = SparkBar
	}
	if width <= 0 {
		width = 20
	}
	s := &Sparkline{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: width, Height: 1}),
		data:          slices.Clone(data),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	s.SetFocusable(false)
	return s
}

func (s *Sparkline) SetData(data []float64) {
	s.data = slices.Clone(data)
	s.MarkDirty()
}

func (s *Sparkline) Push(v float64, maxLen int) {
	s.data = append(s.data, v)
	if maxLen > 0 && len(s.data) > maxLen {
		s.data = s.data[len(s.data)-maxLen:]
	}
	s.MarkDirty()
}

func (s *Sparkline) Min() float64 {
	lo, _ := dataRange(s.data, nil, nil)
	return lo
}

func (s *Sparkline) Max() float64 {
	_, hi := dataRange(s.data, nil, nil)
	return hi
}

func (s *Sparkline) Render() string {
	defer s.MarkClean()
	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	prefix := s.options.Prefix
	suffix := s.options.Suffix
	if len(s.data) > 0 {
		lo, hi := dataRange(s.data, nil, nil)
		if s.options.ShowMin {
			suffix += " min " + formatNumber(lo)
		}
		if s.options.ShowMax {
			suffix += " max " + formatNumber(hi)
		}
		if s.options.ShowLast {
			suffix += " " + formatNumber(s.data[len(s.data)-1])
		}
	}

	plotW := max(1, w-tui.VisibleLength(prefix)-tui.VisibleLength(suffix))
	glyphs := sparkUnicode
	if s.options.Style == SparkASCII || !s.theme.UnicodeEnabled() {
		glyphs = sparkASCII
	}

	var plot strings.Builder
	if len(s.data) > 0 {
		slice := s.data
		if len(slice) > plotW {
			slice = slice[len(slice)-plotW:]
		}
		lo, hi := dataRange(slice, nil, nil)
		span := hi - lo
		for _, v := range slice {
			norm := (v - lo) / span
			idx := int(norm * float64(len(glyphs)-1))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(glyphs) {
				idx = len(glyphs) - 1
			}
			plot.WriteString(glyphs[idx])
		}
	}

	pStr := plot.String()
	if s.theme.ColorCapabilities() > 0 {
		col := s.theme.CurrentTheme().Colors.Success
		if s.options.Color != nil {
			col = *s.options.Color
		}
		pStr = tui.SetForegroundColor(col) + pStr + tui.Reset()
	}

	return tui.FitFrame([]string{prefix + pStr + suffix}, w, h)
}
