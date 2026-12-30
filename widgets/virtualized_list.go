package widgets

import (
	"math"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// VirtualizedListOptions configures an O(viewport) virtualized list widget.
type VirtualizedListOptions struct {
	ItemCount     int
	RenderItem    func(index, width int, selected bool) string
	ShowScrollbar *bool
	OnSelect      func(index int)
}

// VirtualizedList renders only the visible slice of a potentially huge list.
type VirtualizedList struct {
	tui.BaseComponent
	itemCount  int
	renderItem func(index, width int, selected bool) string
	showBar    bool
	cursor     int
	scrollOff  int
	onSelect   func(int)
	theme      *tui.ThemeManager
}

// NewVirtualizedList creates a VirtualizedList.
func NewVirtualizedList(id string, opts VirtualizedListOptions) *VirtualizedList {
	showBar := true
	if opts.ShowScrollbar != nil {
		showBar = *opts.ShowScrollbar
	}
	return &VirtualizedList{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 16}),
		itemCount:     max(0, opts.ItemCount),
		renderItem:    opts.RenderItem,
		showBar:       showBar,
		onSelect:      opts.OnSelect,
		theme:         tui.DefaultThemeManager(),
	}
}

func (vl *VirtualizedList) SetItemCount(n int) {
	vl.itemCount = max(0, n)
	if vl.cursor >= vl.itemCount {
		vl.cursor = max(0, vl.itemCount-1)
	}
	vl.ensureVisible()
	vl.MarkDirty()
}

func (vl *VirtualizedList) ItemCount() int     { return vl.itemCount }
func (vl *VirtualizedList) SelectedIndex() int { return vl.cursor }
func (vl *VirtualizedList) ScrollOffset() int  { return vl.scrollOff }
func (vl *VirtualizedList) SetOnSelect(fn func(int)) {
	vl.onSelect = fn
}

func (vl *VirtualizedList) SelectIndex(idx int) {
	if vl.itemCount == 0 {
		vl.cursor = 0
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= vl.itemCount {
		idx = vl.itemCount - 1
	}
	vl.cursor = idx
	vl.ensureVisible()
	vl.MarkDirty()
}

func (vl *VirtualizedList) ensureVisible() {
	h := max(1, vl.Size().Height)
	if vl.cursor < vl.scrollOff {
		vl.scrollOff = vl.cursor
	} else if vl.cursor >= vl.scrollOff+h {
		vl.scrollOff = vl.cursor - h + 1
	}
	maxOff := max(0, vl.itemCount-h)
	if vl.scrollOff > maxOff {
		vl.scrollOff = maxOff
	}
}

func (vl *VirtualizedList) HandleInput(ev tui.InputEvent) bool {
	if vl.itemCount == 0 {
		return false
	}
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MouseScroll {
		maxOff := max(0, vl.itemCount-vl.Size().Height)
		if ev.Mouse.Button == tui.MouseWheelUp && vl.scrollOff > 0 {
			vl.scrollOff--
			vl.MarkDirty()
		} else if ev.Mouse.Button == tui.MouseWheelDown && vl.scrollOff < maxOff {
			vl.scrollOff++
			vl.MarkDirty()
		}
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}
	h := max(1, vl.Size().Height)
	switch ev.Key {
	case "up", "k":
		vl.SelectIndex(vl.cursor - 1)
		return true
	case "down", "j":
		vl.SelectIndex(vl.cursor + 1)
		return true
	case "pageup":
		vl.SelectIndex(vl.cursor - h)
		return true
	case "pagedown":
		vl.SelectIndex(vl.cursor + h)
		return true
	case "home":
		vl.SelectIndex(0)
		return true
	case "end":
		vl.SelectIndex(vl.itemCount - 1)
		return true
	case "enter":
		if vl.onSelect != nil {
			vl.onSelect(vl.cursor)
			return true
		}
	}
	return false
}

func (vl *VirtualizedList) Render() string {
	defer vl.MarkClean()
	sz := vl.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	vl.ensureVisible()

	barW := 0
	if vl.showBar && w > 1 {
		barW = 1
	}
	itemW := w - barW
	caps := vl.theme.ColorCapabilities()
	colors := vl.theme.CurrentTheme().Colors
	unicode := vl.theme.UnicodeEnabled()

	thumbStart, thumbSize := 0, h
	if barW > 0 && vl.itemCount > h {
		thumbSize = max(1, int(math.Round(float64(h*h)/float64(vl.itemCount))))
		maxOff := max(1, vl.itemCount-h)
		thumbStart = int(math.Round(float64(vl.scrollOff) / float64(maxOff) * float64(h-thumbSize)))
	}
	thumbChar, trackChar := "█", "░"
	if !unicode {
		thumbChar, trackChar = "#", "|"
	}

	lines := make([]string, h)
	for r := 0; r < h; r++ {
		idx := vl.scrollOff + r
		var row string
		if idx < vl.itemCount && vl.renderItem != nil {
			selected := idx == vl.cursor
			row = tui.Fit(vl.renderItem(idx, itemW, selected), itemW)
			if selected && vl.Focused() {
				if caps > 0 {
					row = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
				} else {
					row = tui.Reverse() + row + tui.Reset()
				}
			}
		} else {
			row = strings.Repeat(" ", itemW)
		}
		if barW > 0 {
			bar := " "
			if vl.itemCount > h {
				if r >= thumbStart && r < thumbStart+thumbSize {
					bar = thumbChar
				} else {
					bar = trackChar
				}
				if caps > 0 {
					bar = tui.SetForegroundColor(colors.Muted) + bar + tui.Reset()
				}
			}
			row += bar
		}
		lines[r] = row
	}
	return tui.FitFrame(lines, w, h)
}
