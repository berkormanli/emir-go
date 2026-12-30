package widgets

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// DraggableListItem represents a reorderable row in DraggableList.
type DraggableListItem struct {
	ID       string
	Text     string
	Icon     string
	Disabled bool
	Data     any
}

// DraggableListOptions configures a DraggableList.
type DraggableListOptions struct {
	Items       []DraggableListItem
	ShowHandles *bool
	OnReorder   func(items []DraggableListItem, from, to int)
	OnSelect    func(DraggableListItem, int)
}

// DraggableList is a keyboard-reorderable list. Use Ctrl+D to grab/drop an item
// (arrows move it, Escape cancels), or Shift+Up/Shift+Down for quick swaps.
type DraggableList struct {
	tui.BaseComponent
	items      []DraggableListItem
	options    DraggableListOptions
	cursor     int
	grabbed    bool
	grabStart  int
	scrollOff  int
	theme      *tui.ThemeManager
}

// NewDraggableList creates a DraggableList component.
func NewDraggableList(id string, opts ...DraggableListOptions) *DraggableList {
	var cfg DraggableListOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	return &DraggableList{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 40, Height: 12}),
		items:         slices.Clone(cfg.Items),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
}

func (d *DraggableList) Items() []DraggableListItem { return slices.Clone(d.items) }
func (d *DraggableList) SelectedIndex() int         { return d.cursor }
func (d *DraggableList) IsGrabbing() bool           { return d.grabbed }
func (d *DraggableList) SetOnReorder(fn func([]DraggableListItem, int, int)) {
	d.options.OnReorder = fn
}
func (d *DraggableList) SetOnSelect(fn func(DraggableListItem, int)) {
	d.options.OnSelect = fn
}

func (d *DraggableList) MoveItem(from, to int) bool {
	if from < 0 || from >= len(d.items) || to < 0 || to >= len(d.items) || from == to {
		return false
	}
	it := d.items[from]
	d.items = append(d.items[:from], d.items[from+1:]...)
	d.items = slices.Insert(d.items, to, it)
	d.cursor = to
	if d.options.OnReorder != nil {
		d.options.OnReorder(slices.Clone(d.items), from, to)
	}
	d.MarkDirty()
	return true
}

func (d *DraggableList) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey || len(d.items) == 0 {
		return false
	}
	if ev.Ctrl && ev.Key == "d" {
		if !d.grabbed {
			d.grabbed = true
			d.grabStart = d.cursor
		} else {
			d.grabbed = false
		}
		d.MarkDirty()
		return true
	}
	if d.grabbed {
		switch ev.Key {
		case "up", "k":
			if d.cursor > 0 {
				d.MoveItem(d.cursor, d.cursor-1)
			}
			return true
		case "down", "j":
			if d.cursor < len(d.items)-1 {
				d.MoveItem(d.cursor, d.cursor+1)
			}
			return true
		case "enter":
			d.grabbed = false
			d.MarkDirty()
			return true
		case "escape":
			if d.cursor != d.grabStart {
				d.MoveItem(d.cursor, d.grabStart)
			}
			d.grabbed = false
			d.MarkDirty()
			return true
		}
	}

	switch ev.Key {
	case "up", "k":
		if ev.Shift && d.cursor > 0 {
			d.MoveItem(d.cursor, d.cursor-1)
			return true
		}
		if d.cursor > 0 {
			d.cursor--
			d.MarkDirty()
		}
		return true
	case "down", "j":
		if ev.Shift && d.cursor < len(d.items)-1 {
			d.MoveItem(d.cursor, d.cursor+1)
			return true
		}
		if d.cursor < len(d.items)-1 {
			d.cursor++
			d.MarkDirty()
		}
		return true
	case "enter":
		if d.options.OnSelect != nil && d.cursor >= 0 && d.cursor < len(d.items) {
			d.options.OnSelect(d.items[d.cursor], d.cursor)
			return true
		}
	}
	return false
}

func (d *DraggableList) Render() string {
	defer d.MarkClean()
	sz := d.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	if d.cursor < d.scrollOff {
		d.scrollOff = d.cursor
	} else if d.cursor >= d.scrollOff+h {
		d.scrollOff = d.cursor - h + 1
	}

	caps := d.theme.ColorCapabilities()
	colors := d.theme.CurrentTheme().Colors
	showHandles := boolOpt(d.options.ShowHandles, true)
	handle := "⋮⋮ "
	if !d.theme.UnicodeEnabled() {
		handle = ":: "
	}

	lines := make([]string, h)
	for r := 0; r < h; r++ {
		idx := d.scrollOff + r
		if idx >= len(d.items) {
			lines[r] = strings.Repeat(" ", w)
			continue
		}
		it := d.items[idx]
		var prefix string
		if showHandles {
			prefix = handle
		}
		txt := prefix
		if it.Icon != "" {
			txt += it.Icon + " "
		}
		txt += it.Text
		row := tui.Fit(txt, w)
		if idx == d.cursor && d.grabbed {
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Warning) + tui.SetForegroundColor(colors.Background) + row + tui.Reset()
			} else {
				row = tui.Bold() + tui.Reverse() + row + tui.Reset()
			}
		} else if idx == d.cursor && d.Focused() {
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
			} else {
				row = tui.Reverse() + row + tui.Reset()
			}
		}
		lines[r] = row
	}
	return tui.FitFrame(lines, w, h)
}
