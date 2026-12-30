package widgets

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// Tab describes a single entry in a TabBar.
type Tab struct {
	ID       string
	Label    string
	Content  string
	Closable bool
	Icon     string
	Disabled bool
	Badge    string
}

// TabBarOptions configures a TabBar widget.
type TabBarOptions struct {
	Tabs             []Tab
	Orientation      string // "horizontal" (default) or "vertical"
	ShowAddButton    bool
	ShowCloseButtons bool
}

type tabSpan struct {
	index   int
	x0, x1  int
	closeX0 int
	closeX1 int
}

// TabBar displays selectable tabs horizontally or vertically with optional
// badges, close buttons, and an add button.
type TabBar struct {
	tui.BaseComponent
	tabs       []Tab
	activeID   string
	selected   int
	options    TabBarOptions
	theme      *tui.ThemeManager
	lastSpans  []tabSpan
	scrollOff  int
	onChange   func(Tab)
	onClose    func(Tab)
	onAdd      func()
}

// NewTabBar creates a TabBar with initial tabs and options.
func NewTabBar(id string, opts ...TabBarOptions) *TabBar {
	var cfg TabBarOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Orientation == "" {
		cfg.Orientation = "horizontal"
	}
	sz := tui.Size{Width: 80, Height: 1}
	if cfg.Orientation == "vertical" {
		sz = tui.Size{Width: 22, Height: 10}
	}
	tb := &TabBar{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, sz),
		tabs:          slices.Clone(cfg.Tabs),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	for i, t := range tb.tabs {
		if !t.Disabled {
			tb.activeID = t.ID
			tb.selected = i
			break
		}
	}
	return tb
}

func (tb *TabBar) SetOnChange(fn func(Tab)) { tb.onChange = fn }
func (tb *TabBar) SetOnClose(fn func(Tab))  { tb.onClose = fn }
func (tb *TabBar) SetOnAdd(fn func())       { tb.onAdd = fn }

// Tabs returns a copy of the tabs.
func (tb *TabBar) Tabs() []Tab { return slices.Clone(tb.tabs) }

// ActiveID returns the active tab ID.
func (tb *TabBar) ActiveID() string { return tb.activeID }

// ActiveTab returns a pointer to the active tab, or nil.
func (tb *TabBar) ActiveTab() *Tab {
	for i := range tb.tabs {
		if tb.tabs[i].ID == tb.activeID {
			t := tb.tabs[i]
			return &t
		}
	}
	return nil
}

// AddTab appends a tab (activating it if it is the first enabled tab).
func (tb *TabBar) AddTab(tab Tab) {
	tb.tabs = append(tb.tabs, tab)
	if tb.activeID == "" && !tab.Disabled {
		tb.activeID = tab.ID
		tb.selected = len(tb.tabs) - 1
	}
	tb.MarkDirty()
}

// SetActive activates the tab with id. Returns false if missing or disabled.
func (tb *TabBar) SetActive(id string) bool {
	for i, t := range tb.tabs {
		if t.ID == id && !t.Disabled {
			changed := tb.activeID != id
			tb.activeID = id
			tb.selected = i
			if changed && tb.onChange != nil {
				tb.onChange(t)
			}
			tb.MarkDirty()
			return true
		}
	}
	return false
}

// CloseTab removes the tab with id if it exists and is closable.
func (tb *TabBar) CloseTab(id string) bool {
	for i, t := range tb.tabs {
		if t.ID == id {
			if !t.Closable {
				return false
			}
			tb.tabs = append(tb.tabs[:i], tb.tabs[i+1:]...)
			if tb.onClose != nil {
				tb.onClose(t)
			}
			if tb.activeID == id {
				tb.activeID = ""
				tb.selected = 0
				for j, nt := range tb.tabs {
					if !nt.Disabled {
						tb.activeID = nt.ID
						tb.selected = j
						if tb.onChange != nil {
							tb.onChange(nt)
						}
						break
					}
				}
			}
			tb.MarkDirty()
			return true
		}
	}
	return false
}

func (tb *TabBar) moveActive(delta int) {
	if len(tb.tabs) == 0 {
		return
	}
	cur := tb.selected
	for step := 1; step <= len(tb.tabs); step++ {
		next := (cur + delta*step + len(tb.tabs)*2) % len(tb.tabs)
		if !tb.tabs[next].Disabled {
			tb.SetActive(tb.tabs[next].ID)
			return
		}
	}
}

func (tb *TabBar) tabLabel(t Tab) string {
	var parts []string
	if t.Icon != "" {
		parts = append(parts, t.Icon)
	}
	parts = append(parts, t.Label)
	if t.Badge != "" {
		parts = append(parts, fmt.Sprintf("(%s)", t.Badge))
	}
	return strings.Join(parts, " ")
}

func (tb *TabBar) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MousePress && ev.Mouse.Button == tui.MouseLeft {
		pos := tb.Position()
		if tb.options.Orientation == "vertical" {
			row := ev.Mouse.Y - pos.Y + tb.scrollOff
			if row >= 0 && row < len(tb.tabs) && !tb.tabs[row].Disabled {
				tb.SetActive(tb.tabs[row].ID)
				return true
			}
			if tb.options.ShowAddButton && row == len(tb.tabs) && tb.onAdd != nil {
				tb.onAdd()
				return true
			}
			return false
		}
		rx := ev.Mouse.X - pos.X
		for _, sp := range tb.lastSpans {
			if rx >= sp.x0 && rx < sp.x1 {
				if sp.index == len(tb.tabs) {
					if tb.onAdd != nil {
						tb.onAdd()
					}
					return true
				}
				if sp.closeX1 > sp.closeX0 && rx >= sp.closeX0 && rx < sp.closeX1 {
					return tb.CloseTab(tb.tabs[sp.index].ID)
				}
				return tb.SetActive(tb.tabs[sp.index].ID)
			}
		}
		return false
	}

	if ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "left", "h":
		if tb.options.Orientation == "horizontal" {
			tb.moveActive(-1)
			return true
		}
	case "right", "l":
		if tb.options.Orientation == "horizontal" {
			tb.moveActive(1)
			return true
		}
	case "up", "k":
		if tb.options.Orientation == "vertical" {
			tb.moveActive(-1)
			return true
		}
	case "down", "j":
		if tb.options.Orientation == "vertical" {
			tb.moveActive(1)
			return true
		}
	case "delete", "backspace":
		if tb.activeID != "" {
			return tb.CloseTab(tb.activeID)
		}
	case "+":
		if tb.options.ShowAddButton && tb.onAdd != nil {
			tb.onAdd()
			return true
		}
	}
	return false
}

func (tb *TabBar) Render() string {
	defer tb.MarkClean()
	sz := tb.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := tb.theme.ColorCapabilities()
	colors := tb.theme.CurrentTheme().Colors
	closeGlyph := "×"
	if !tb.theme.UnicodeEnabled() {
		closeGlyph = "x"
	}

	if tb.options.Orientation == "vertical" {
		if tb.selected < tb.scrollOff {
			tb.scrollOff = tb.selected
		} else if tb.selected >= tb.scrollOff+h {
			tb.scrollOff = tb.selected - h + 1
		}
		lines := make([]string, 0, h)
		for r := 0; r < h; r++ {
			idx := tb.scrollOff + r
			if idx < len(tb.tabs) {
				t := tb.tabs[idx]
				raw := " " + tb.tabLabel(t)
				if tb.options.ShowCloseButtons && t.Closable {
					raw += " " + closeGlyph
				}
				line := tui.Fit(raw, w)
				if t.ID == tb.activeID {
					if caps > 0 {
						line = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + line + tui.Reset()
					} else {
						line = tui.Reverse() + line + tui.Reset()
					}
				} else if t.Disabled && caps > 0 {
					line = tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + line + tui.Reset()
				}
				lines = append(lines, line)
			} else if idx == len(tb.tabs) && tb.options.ShowAddButton {
				lines = append(lines, tui.Fit(" + New", w))
			} else {
				lines = append(lines, strings.Repeat(" ", w))
			}
		}
		return tui.FitFrame(lines, w, h)
	}

	// Horizontal strip.
	tb.lastSpans = tb.lastSpans[:0]
	var strip strings.Builder
	col := 0
	for i, t := range tb.tabs {
		if i > 0 {
			strip.WriteByte(' ')
			col++
		}
		lbl := " " + tb.tabLabel(t)
		closeStart, closeEnd := 0, 0
		suffix := " "
		if tb.options.ShowCloseButtons && t.Closable {
			closeStart = col + tui.VisibleLength(lbl) + 1
			closeEnd = closeStart + tui.VisibleLength(closeGlyph)
			suffix = " " + closeGlyph + " "
		}
		raw := lbl + suffix
		rw := tui.VisibleLength(raw)
		tb.lastSpans = append(tb.lastSpans, tabSpan{index: i, x0: col, x1: col + rw, closeX0: closeStart, closeX1: closeEnd})
		switch {
		case t.ID == tb.activeID:
			if caps > 0 {
				strip.WriteString(tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + raw + tui.Reset())
			} else {
				strip.WriteString(tui.Reverse() + raw + tui.Reset())
			}
		case t.Disabled:
			if caps > 0 {
				strip.WriteString(tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + raw + tui.Reset())
			} else {
				strip.WriteString(tui.Dim() + raw + tui.Reset())
			}
		default:
			if caps > 0 {
				strip.WriteString(tui.SetForegroundColor(colors.TextSecondary) + raw + tui.Reset())
			} else {
				strip.WriteString(raw)
			}
		}
		col += rw
	}
	if tb.options.ShowAddButton {
		add := " + "
		if col > 0 {
			strip.WriteByte(' ')
			col++
		}
		aw := tui.VisibleLength(add)
		tb.lastSpans = append(tb.lastSpans, tabSpan{index: len(tb.tabs), x0: col, x1: col + aw})
		strip.WriteString(tui.Bold() + add + tui.Reset())
	}

	return tui.FitFrame([]string{strip.String()}, w, h)
}
