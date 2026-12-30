package widgets

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// VirtualizedTableOptions configures an O(viewport) virtualized table.
type VirtualizedTableOptions struct {
	Columns       []TableColumn
	RowCount      int
	RowAt         func(index int) map[string]any
	ShowHeader    *bool
	ShowScrollbar *bool
	OnSelect      func(row map[string]any, index int)
}

// VirtualizedTable renders only the visible rows of very large datasets.
type VirtualizedTable struct {
	tui.BaseComponent
	options   VirtualizedTableOptions
	cursor    int
	scrollOff int
	theme     *tui.ThemeManager
}

// NewVirtualizedTable creates a VirtualizedTable component.
func NewVirtualizedTable(id string, opts VirtualizedTableOptions) *VirtualizedTable {
	opts.Columns = slices.Clone(opts.Columns)
	return &VirtualizedTable{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 70, Height: 16}),
		options:       opts,
		theme:         tui.DefaultThemeManager(),
	}
}

func (vt *VirtualizedTable) SetRowCount(n int) {
	vt.options.RowCount = max(0, n)
	if vt.cursor >= vt.options.RowCount {
		vt.cursor = max(0, vt.options.RowCount-1)
	}
	vt.ensureVisible()
	vt.MarkDirty()
}

func (vt *VirtualizedTable) SelectedIndex() int { return vt.cursor }

func (vt *VirtualizedTable) bodyHeight() int {
	h := vt.Size().Height
	if boolOpt(vt.options.ShowHeader, true) {
		h -= 2
	}
	return max(0, h)
}

func (vt *VirtualizedTable) ensureVisible() {
	bh := max(1, vt.bodyHeight())
	if vt.cursor < vt.scrollOff {
		vt.scrollOff = vt.cursor
	} else if vt.cursor >= vt.scrollOff+bh {
		vt.scrollOff = vt.cursor - bh + 1
	}
	maxOff := max(0, vt.options.RowCount-bh)
	if vt.scrollOff > maxOff {
		vt.scrollOff = maxOff
	}
}

func (vt *VirtualizedTable) HandleInput(ev tui.InputEvent) bool {
	if vt.options.RowCount == 0 {
		return false
	}
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MouseScroll {
		maxOff := max(0, vt.options.RowCount-vt.bodyHeight())
		if ev.Mouse.Button == tui.MouseWheelUp && vt.scrollOff > 0 {
			vt.scrollOff--
			vt.MarkDirty()
		} else if ev.Mouse.Button == tui.MouseWheelDown && vt.scrollOff < maxOff {
			vt.scrollOff++
			vt.MarkDirty()
		}
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}
	bh := max(1, vt.bodyHeight())
	switch ev.Key {
	case "up", "k":
		if vt.cursor > 0 {
			vt.cursor--
			vt.ensureVisible()
			vt.MarkDirty()
		}
		return true
	case "down", "j":
		if vt.cursor < vt.options.RowCount-1 {
			vt.cursor++
			vt.ensureVisible()
			vt.MarkDirty()
		}
		return true
	case "pageup":
		vt.cursor = max(0, vt.cursor-bh)
		vt.ensureVisible()
		vt.MarkDirty()
		return true
	case "pagedown":
		vt.cursor = min(vt.options.RowCount-1, vt.cursor+bh)
		vt.ensureVisible()
		vt.MarkDirty()
		return true
	case "home":
		vt.cursor = 0
		vt.ensureVisible()
		vt.MarkDirty()
		return true
	case "end":
		vt.cursor = vt.options.RowCount - 1
		vt.ensureVisible()
		vt.MarkDirty()
		return true
	case "enter":
		if vt.options.OnSelect != nil && vt.options.RowAt != nil {
			vt.options.OnSelect(vt.options.RowAt(vt.cursor), vt.cursor)
			return true
		}
	}
	return false
}

func (vt *VirtualizedTable) Render() string {
	defer vt.MarkClean()
	sz := vt.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	vt.ensureVisible()

	barW := 0
	if boolOpt(vt.options.ShowScrollbar, true) && w > 1 {
		barW = 1
	}
	contentW := w - barW
	caps := vt.theme.ColorCapabilities()
	colors := vt.theme.CurrentTheme().Colors
	uni := vt.theme.UnicodeEnabled()
	sep, hch := "│", "─"
	if !uni {
		sep, hch = "|", "-"
	}

	nCols := len(vt.options.Columns)
	widths := make([]int, nCols)
	if nCols > 0 {
		usable := max(nCols, contentW-(nCols-1))
		fixed, auto := 0, 0
		for i, c := range vt.options.Columns {
			if c.Width > 0 {
				widths[i] = c.Width
				fixed += c.Width
			} else {
				auto++
			}
		}
		rem := max(0, usable-fixed)
		for i, c := range vt.options.Columns {
			if c.Width <= 0 && auto > 0 {
				widths[i] = max(3, rem/auto)
				rem -= widths[i]
				auto--
			}
		}
	}

	var lines []string
	if boolOpt(vt.options.ShowHeader, true) {
		hdr := make([]string, nCols)
		for i, c := range vt.options.Columns {
			hdr[i] = alignCell(c.Header, widths[i], c.Align, "…")
		}
		hl := tui.Fit(strings.Join(hdr, sep), contentW)
		if caps > 0 {
			hl = tui.Bold() + tui.SetForegroundColor(colors.Primary) + hl + tui.Reset()
		}
		lines = append(lines, hl+strings.Repeat(" ", barW))
		lines = append(lines, strings.Repeat(hch, contentW)+strings.Repeat(" ", barW))
	}

	bh := vt.bodyHeight()
	thumbStart, thumbSize := 0, bh
	if barW > 0 && vt.options.RowCount > bh && bh > 0 {
		thumbSize = max(1, int(math.Round(float64(bh*bh)/float64(vt.options.RowCount))))
		maxOff := max(1, vt.options.RowCount-bh)
		thumbStart = int(math.Round(float64(vt.scrollOff) / float64(maxOff) * float64(bh-thumbSize)))
	}
	thumbChar, trackChar := "█", "░"
	if !uni {
		thumbChar, trackChar = "#", "|"
	}

	for r := 0; r < bh; r++ {
		idx := vt.scrollOff + r
		rowStr := strings.Repeat(" ", contentW)
		if idx < vt.options.RowCount && vt.options.RowAt != nil {
			data := vt.options.RowAt(idx)
			cells := make([]string, nCols)
			for i, col := range vt.options.Columns {
				val := data[col.Key]
				txt := ""
				if col.Format != nil {
					txt = col.Format(val, data)
				} else if val != nil {
					txt = fmt.Sprint(val)
				}
				cells[i] = alignCell(txt, widths[i], col.Align, "…")
			}
			rowStr = tui.Fit(strings.Join(cells, sep), contentW)
			if idx == vt.cursor && vt.Focused() {
				if caps > 0 {
					rowStr = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + rowStr + tui.Reset()
				} else {
					rowStr = tui.Reverse() + rowStr + tui.Reset()
				}
			}
		}
		if barW > 0 {
			bar := " "
			if vt.options.RowCount > bh {
				if r >= thumbStart && r < thumbStart+thumbSize {
					bar = thumbChar
				} else {
					bar = trackChar
				}
			}
			rowStr += bar
		}
		lines = append(lines, rowStr)
	}
	return tui.FitFrame(lines, w, h)
}
