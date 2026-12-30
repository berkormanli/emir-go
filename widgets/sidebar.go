package widgets

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// SidebarItem represents a navigation entry inside a Sidebar.
type SidebarItem struct {
	ID       string
	Label    string
	Icon     string
	Badge    string
	Disabled bool
	Children []SidebarItem
}

// SidebarOptions configures a Sidebar navigation panel.
type SidebarOptions struct {
	Title      string
	Items      []SidebarItem
	Collapsed  bool
	ShowBorder *bool
	OnSelect   func(SidebarItem)
}

type flatSidebarItem struct {
	item  SidebarItem
	depth int
}

// Sidebar is a collapsible vertical navigation menu with icons and badges.
type Sidebar struct {
	tui.BaseComponent
	items     []SidebarItem
	options   SidebarOptions
	collapsed bool
	expanded  map[string]bool
	flat      []flatSidebarItem
	cursor    int
	scrollOff int
	theme     *tui.ThemeManager
}

// NewSidebar creates a Sidebar component.
func NewSidebar(id string, opts ...SidebarOptions) *Sidebar {
	var cfg SidebarOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	w := 24
	if cfg.Collapsed {
		w = 5
	}
	s := &Sidebar{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: w, Height: 16}),
		items:         slices.Clone(cfg.Items),
		options:       cfg,
		collapsed:     cfg.Collapsed,
		expanded:      make(map[string]bool),
		theme:         tui.DefaultThemeManager(),
	}
	for _, it := range s.items {
		if len(it.Children) > 0 {
			s.expanded[it.ID] = true
		}
	}
	s.rebuild()
	return s
}

func (s *Sidebar) Collapsed() bool         { return s.collapsed }
func (s *Sidebar) SetCollapsed(c bool)     { s.collapsed = c; s.MarkDirty() }
func (s *Sidebar) ToggleCollapse()         { s.collapsed = !s.collapsed; s.MarkDirty() }
func (s *Sidebar) SetOnSelect(fn func(SidebarItem)) { s.options.OnSelect = fn }

func (s *Sidebar) SelectedItem() *SidebarItem {
	if s.cursor < 0 || s.cursor >= len(s.flat) {
		return nil
	}
	it := s.flat[s.cursor].item
	return &it
}

func (s *Sidebar) rebuild() {
	s.flat = s.flat[:0]
	var walk func([]SidebarItem, int)
	walk = func(list []SidebarItem, depth int) {
		for _, it := range list {
			s.flat = append(s.flat, flatSidebarItem{item: it, depth: depth})
			if len(it.Children) > 0 && s.expanded[it.ID] && !s.collapsed {
				walk(it.Children, depth+1)
			}
		}
	}
	walk(s.items, 0)
	if s.cursor >= len(s.flat) {
		s.cursor = max(0, len(s.flat)-1)
	}
}

func (s *Sidebar) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey || len(s.flat) == 0 {
		return false
	}
	switch ev.Key {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
			s.MarkDirty()
		}
		return true
	case "down", "j":
		if s.cursor < len(s.flat)-1 {
			s.cursor++
			s.MarkDirty()
		}
		return true
	case "enter", "space", " ":
		it := s.flat[s.cursor].item
		if it.Disabled {
			return false
		}
		if len(it.Children) > 0 {
			s.expanded[it.ID] = !s.expanded[it.ID]
			s.rebuild()
			s.MarkDirty()
			return true
		}
		if s.options.OnSelect != nil {
			s.options.OnSelect(it)
		}
		return true
	case "b":
		if ev.Ctrl {
			s.ToggleCollapse()
			s.rebuild()
			return true
		}
	}
	return false
}

func (s *Sidebar) Render() string {
	defer s.MarkClean()
	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := s.theme.ColorCapabilities()
	colors := s.theme.CurrentTheme().Colors
	border := boolOpt(s.options.ShowBorder, true) && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}
	bodyH := h
	if border {
		bodyH = h - 2
	}

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	if border {
		chars = s.theme.EffectiveBorderChars(tui.BorderSingle)
		if caps > 0 {
			col := colors.Border
			if s.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if !s.collapsed && s.options.Title != "" && innerW >= 2 {
			t := tui.Truncate(" "+s.options.Title+" ", innerW, "")
			tw := tui.VisibleLength(t)
			padL := 1
			if innerW <= tw {
				padL = 0
			}
			padR := max(0, innerW-padL-tw)
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)
	}

	for r := 0; r < bodyH; r++ {
		idx := s.scrollOff + r
		row := strings.Repeat(" ", innerW)
		if idx < len(s.flat) {
			fi := s.flat[idx]
			if s.collapsed {
				glyph := fi.item.Icon
				if glyph == "" && len([]rune(fi.item.Label)) > 0 {
					glyph = string([]rune(fi.item.Label)[0])
				}
				row = tui.Fit(" "+glyph, innerW)
			} else {
				indent := strings.Repeat("  ", fi.depth)
				lbl := fi.item.Label
				if fi.item.Icon != "" {
					lbl = fi.item.Icon + " " + lbl
				}
				badge := ""
				if fi.item.Badge != "" {
					badge = fmt.Sprintf(" (%s)", fi.item.Badge)
				}
				avail := max(0, innerW-tui.VisibleLength(indent)-tui.VisibleLength(badge))
				row = tui.Fit(indent+tui.Truncate(lbl, avail, "…")+badge, innerW)
			}
			if idx == s.cursor && s.Focused() {
				if caps > 0 {
					row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
				} else {
					row = tui.Reverse() + row + tui.Reset()
				}
			} else if fi.item.Disabled && caps > 0 {
				row = tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + row + tui.Reset()
			}
		}
		if border {
			lines = append(lines, bStart+chars.Vertical+bEnd+row+bStart+chars.Vertical+bEnd)
		} else {
			lines = append(lines, row)
		}
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}
	return tui.FitFrame(lines, w, h)
}
