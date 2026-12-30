package charts

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// HeatmapOptions configures a Heatmap chart.
type HeatmapOptions struct {
	Title      string
	RowLabels  []string
	ColLabels  []string
	ShowLegend bool
}

var (
	heatUnicode = []string{" ", "░", "▒", "▓", "█"}
	heatASCII   = []string{" ", ".", ":", "+", "#"}
	heatColors  = []int{8, 4, 6, 3, 1}
)

// Heatmap renders a 2D intensity matrix with optional row/column labels.
type Heatmap struct {
	tui.BaseComponent
	data    [][]float64
	options HeatmapOptions
	theme   *tui.ThemeManager
}

// NewHeatmap creates a Heatmap component.
func NewHeatmap(id string, data [][]float64, opts ...HeatmapOptions) *Heatmap {
	var cfg HeatmapOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	hm := &Heatmap{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 40, Height: 12}),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	hm.SetFocusable(false)
	hm.SetData(data)
	return hm
}

func (h *Heatmap) SetData(data [][]float64) {
	cp := make([][]float64, len(data))
	for i, row := range data {
		cp[i] = slices.Clone(row)
	}
	h.data = cp
	h.MarkDirty()
}

func (h *Heatmap) Render() string {
	defer h.MarkClean()
	sz := h.Size()
	w, height := sz.Width, sz.Height
	if w <= 0 || height <= 0 {
		return tui.FitFrame(nil, w, height)
	}

	var lines []string
	if h.options.Title != "" {
		lines = append(lines, tui.Bold()+tui.Fit(h.options.Title, w)+tui.Reset())
	}
	if len(h.data) == 0 {
		return tui.FitFrame(lines, w, height)
	}

	var flat []float64
	maxCols := 0
	for _, row := range h.data {
		if len(row) > maxCols {
			maxCols = len(row)
		}
		flat = append(flat, row...)
	}
	lo, hi := dataRange(flat, nil, nil)
	span := hi - lo

	rowLblW := 0
	for _, lbl := range h.options.RowLabels {
		if l := tui.VisibleLength(lbl); l > rowLblW {
			rowLblW = l
		}
	}
	if rowLblW > 0 {
		rowLblW++
	}
	cellW := max(1, (w-rowLblW)/max(1, maxCols))
	caps := h.theme.ColorCapabilities()
	uni := h.theme.UnicodeEnabled()
	glyphs := heatUnicode
	if !uni {
		glyphs = heatASCII
	}

	for r, row := range h.data {
		if len(lines) >= height {
			break
		}
		var b strings.Builder
		if rowLblW > 0 {
			lbl := ""
			if r < len(h.options.RowLabels) {
				lbl = h.options.RowLabels[r]
			}
			b.WriteString(tui.Fit(lbl, rowLblW))
		}
		for c := 0; c < maxCols; c++ {
			v := lo
			if c < len(row) {
				v = row[c]
			}
			norm := clamp01((v - lo) / span)
			idx := int(norm * float64(len(glyphs)-1))
			cell := strings.Repeat(glyphs[idx], cellW)
			if caps > 0 {
				cell = tui.SetForegroundColor(heatColors[idx]) + cell + tui.Reset()
			}
			b.WriteString(cell)
		}
		lines = append(lines, b.String())
	}

	if h.options.ShowLegend && len(lines) < height {
		var leg strings.Builder
		leg.WriteString("low ")
		for i, g := range glyphs {
			if caps > 0 {
				leg.WriteString(tui.SetForegroundColor(heatColors[i]) + g + tui.Reset())
			} else {
				leg.WriteString(g)
			}
		}
		leg.WriteString(" high")
		lines = append(lines, tui.Fit(leg.String(), w))
	}

	return tui.FitFrame(lines, w, height)
}
