// Package widgets provides higher-level interactive terminal UI widgets
// built on top of emir-go's tui package.
package widgets

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// MenuItem represents a single entry in a Menu. Items with SubItems open as a
// nested submenu when selected.
type MenuItem struct {
	ID          string
	Label       string
	Value       any
	Description string
	Disabled    bool
	Separator   bool
	Shortcut    string
	Icon        string
	SubItems    []MenuItem
}

func (m MenuItem) isSelectable() bool { return !m.Disabled && !m.Separator }
func (m MenuItem) hasSubmenu() bool   { return len(m.SubItems) > 0 }

// MenuOptions configures Menu rendering and navigation behavior.
type MenuOptions struct {
	Title               string
	ShowBorder          *bool
	ShowShortcuts       *bool
	ShowIcons           bool
	ShowDescriptions    bool
	CycleSelection      *bool
	BorderStyle         tui.BorderType
	ShowBreadcrumb      *bool
	BreadcrumbSeparator string
	MaxVisibleItems     int
}

type menuLevel struct {
	items         []MenuItem
	selectedIndex int
	scrollTop     int
	parent        MenuItem
}

// Menu is an interactive keyboard- and mouse-driven menu with nested submenus,
// breadcrumb titles, shortcuts, and scrolling.
type Menu struct {
	tui.BaseComponent
	rootItems     []MenuItem
	items         []MenuItem
	selectedIndex int
	scrollTop     int
	stack         []menuLevel
	options       MenuOptions
	theme         *tui.ThemeManager

	onSelect    func(MenuItem)
	onCancel    func()
	onNavigate  func([]MenuItem)
	onHighlight func(*MenuItem)
}

// NewMenu creates a Menu sized to fit its items and options.
func NewMenu(id string, items []MenuItem, opts ...MenuOptions) *Menu {
	var cfg MenuOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderSingle
	}
	cloned := slices.Clone(items)
	size := calculateMenuSize(cloned, cfg)
	m := &Menu{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, size),
		rootItems:     cloned,
		items:         cloned,
		selectedIndex: firstSelectableIndex(cloned),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	return m
}

func boolOpt(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func firstSelectableIndex(items []MenuItem) int {
	for i, it := range items {
		if it.isSelectable() {
			return i
		}
	}
	return -1
}

func lastSelectableIndex(items []MenuItem) int {
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].isSelectable() {
			return i
		}
	}
	return -1
}

func collectMenuLevels(items []MenuItem) [][]MenuItem {
	levels := [][]MenuItem{items}
	for _, it := range items {
		if it.hasSubmenu() {
			levels = append(levels, collectMenuLevels(it.SubItems)...)
		}
	}
	return levels
}

func menuItemWidth(it MenuItem, opts MenuOptions) int {
	w := tui.VisibleLength(it.Label)
	if it.Icon != "" && opts.ShowIcons {
		w += tui.VisibleLength(it.Icon) + 1
	}
	if it.Shortcut != "" && boolOpt(opts.ShowShortcuts, true) {
		w += tui.VisibleLength(it.Shortcut) + 3
	}
	if it.Description != "" && opts.ShowDescriptions {
		w += tui.VisibleLength(it.Description) + 3
	}
	if it.hasSubmenu() {
		w += 2
	}
	return w
}

func calculateMenuSize(items []MenuItem, opts MenuOptions) tui.Size {
	levels := collectMenuLevels(items)
	maxW := tui.VisibleLength(opts.Title) + 4
	maxRows := 0
	for _, lvl := range levels {
		if len(lvl) > maxRows {
			maxRows = len(lvl)
		}
		for _, it := range lvl {
			if w := menuItemWidth(it, opts) + 4; w > maxW {
				maxW = w
			}
		}
	}
	if opts.MaxVisibleItems > 0 && maxRows > opts.MaxVisibleItems {
		maxRows = opts.MaxVisibleItems
	}
	borderPad := 0
	if boolOpt(opts.ShowBorder, true) && opts.BorderStyle != tui.BorderNone {
		borderPad = 2
	}
	titleRows := 0
	if opts.Title != "" && borderPad == 0 {
		titleRows = 1
	}
	return tui.Size{
		Width:  max(16, maxW+borderPad),
		Height: max(3, maxRows+borderPad+titleRows),
	}
}

// SetOnSelect registers a callback fired when a leaf item is activated.
func (m *Menu) SetOnSelect(fn func(MenuItem)) { m.onSelect = fn }

// SetOnCancel registers a callback fired when Escape is pressed at root level.
func (m *Menu) SetOnCancel(fn func()) { m.onCancel = fn }

// SetOnNavigate registers a callback fired when entering or leaving submenus.
func (m *Menu) SetOnNavigate(fn func([]MenuItem)) { m.onNavigate = fn }

// SetOnHighlight registers a callback fired when the highlighted item changes.
func (m *Menu) SetOnHighlight(fn func(*MenuItem)) { m.onHighlight = fn }

// SetItems replaces the menu's items and resets navigation to the root level.
func (m *Menu) SetItems(items []MenuItem) {
	m.rootItems = slices.Clone(items)
	m.items = m.rootItems
	m.stack = nil
	m.scrollTop = 0
	m.selectedIndex = firstSelectableIndex(m.items)
	m.MarkDirty()
}

// SelectedIndex returns the 0-based index of the currently highlighted item.
func (m *Menu) SelectedIndex() int { return m.selectedIndex }

// SelectedItem returns a pointer to the currently highlighted item, or nil.
func (m *Menu) SelectedItem() *MenuItem {
	if m.selectedIndex < 0 || m.selectedIndex >= len(m.items) {
		return nil
	}
	it := m.items[m.selectedIndex]
	return &it
}

// SelectIndex highlights index if it is selectable.
func (m *Menu) SelectIndex(index int) bool {
	if index < 0 || index >= len(m.items) || !m.items[index].isSelectable() {
		return false
	}
	if m.selectedIndex != index {
		m.selectedIndex = index
		m.ensureVisible()
		m.emitHighlight()
		m.MarkDirty()
	}
	return true
}

// Depth returns the current submenu nesting depth (0 at root).
func (m *Menu) Depth() int { return len(m.stack) }

// Breadcrumb returns the chain of parent submenu items from root to current.
func (m *Menu) Breadcrumb() []MenuItem {
	path := make([]MenuItem, len(m.stack))
	for i, lvl := range m.stack {
		path[i] = lvl.parent
	}
	return path
}

// GoBack pops one submenu level if inside a submenu.
func (m *Menu) GoBack() bool {
	if len(m.stack) == 0 {
		return false
	}
	prev := m.stack[len(m.stack)-1]
	m.stack = m.stack[:len(m.stack)-1]
	m.items = prev.items
	m.selectedIndex = prev.selectedIndex
	m.scrollTop = prev.scrollTop
	m.ensureVisible()
	m.emitNavigate()
	m.emitHighlight()
	m.MarkDirty()
	return true
}

func (m *Menu) enterSubmenu(item MenuItem) {
	m.stack = append(m.stack, menuLevel{
		items:         m.items,
		selectedIndex: m.selectedIndex,
		scrollTop:     m.scrollTop,
		parent:        item,
	})
	m.items = slices.Clone(item.SubItems)
	m.scrollTop = 0
	m.selectedIndex = firstSelectableIndex(m.items)
	m.emitNavigate()
	m.emitHighlight()
	m.MarkDirty()
}

func (m *Menu) emitHighlight() {
	if m.onHighlight != nil {
		m.onHighlight(m.SelectedItem())
	}
}

func (m *Menu) emitNavigate() {
	if m.onNavigate != nil {
		m.onNavigate(m.Breadcrumb())
	}
}

func (m *Menu) hasBorder() bool {
	return boolOpt(m.options.ShowBorder, true) && m.options.BorderStyle != tui.BorderNone
}

func (m *Menu) viewportHeight() int {
	h := m.Size().Height
	if m.hasBorder() {
		h -= 2
	} else if m.options.Title != "" || len(m.stack) > 0 {
		h--
	}
	if m.options.MaxVisibleItems > 0 && h > m.options.MaxVisibleItems {
		h = m.options.MaxVisibleItems
	}
	return max(0, h)
}

func (m *Menu) ensureVisible() {
	vh := m.viewportHeight()
	if vh <= 0 || m.selectedIndex < 0 {
		return
	}
	if m.selectedIndex < m.scrollTop {
		m.scrollTop = m.selectedIndex
	} else if m.selectedIndex >= m.scrollTop+vh {
		m.scrollTop = m.selectedIndex - vh + 1
	}
	maxScroll := max(0, len(m.items)-vh)
	if m.scrollTop > maxScroll {
		m.scrollTop = maxScroll
	}
	if m.scrollTop < 0 {
		m.scrollTop = 0
	}
}

func (m *Menu) move(delta int) {
	if len(m.items) == 0 {
		return
	}
	cycle := boolOpt(m.options.CycleSelection, true)
	idx := m.selectedIndex
	if idx < 0 {
		if delta >= 0 {
			m.SelectIndex(firstSelectableIndex(m.items))
		} else {
			m.SelectIndex(lastSelectableIndex(m.items))
		}
		return
	}
	for step := 1; step <= len(m.items); step++ {
		next := idx + delta*step
		if cycle {
			next = (next%len(m.items) + len(m.items)) % len(m.items)
		} else if next < 0 || next >= len(m.items) {
			return
		}
		if m.items[next].isSelectable() {
			m.SelectIndex(next)
			return
		}
	}
}

func (m *Menu) activateSelected() bool {
	item := m.SelectedItem()
	if item == nil || !item.isSelectable() {
		return false
	}
	if item.hasSubmenu() {
		m.enterSubmenu(*item)
		return true
	}
	if m.onSelect != nil {
		m.onSelect(*item)
	}
	m.MarkDirty()
	return true
}

// HandleInput processes keyboard navigation, shortcuts, submenu navigation,
// and mouse click/wheel events.
func (m *Menu) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil {
		return m.handleMouse(ev.Mouse)
	}
	if ev.Type != tui.EventKey {
		return false
	}

	switch ev.Key {
	case "up", "k":
		if !ev.Ctrl && !ev.Alt {
			m.move(-1)
			return true
		}
	case "down", "j":
		if !ev.Ctrl && !ev.Alt {
			m.move(1)
			return true
		}
	case "home":
		m.SelectIndex(firstSelectableIndex(m.items))
		return true
	case "end":
		m.SelectIndex(lastSelectableIndex(m.items))
		return true
	case "enter", "space", " ":
		if !ev.Ctrl && !ev.Alt {
			return m.activateSelected()
		}
	case "right":
		if it := m.SelectedItem(); it != nil && it.hasSubmenu() {
			m.enterSubmenu(*it)
			return true
		}
	case "left", "backspace":
		return m.GoBack()
	case "escape":
		if m.GoBack() {
			return true
		}
		if m.onCancel != nil {
			m.onCancel()
		}
		return true
	}

	// Single-letter shortcut match.
	if !ev.Ctrl && !ev.Alt && len(ev.Key) == 1 && boolOpt(m.options.ShowShortcuts, true) {
		key := strings.ToLower(ev.Key)
		for i, it := range m.items {
			if it.isSelectable() && it.Shortcut != "" && strings.ToLower(it.Shortcut) == key {
				m.SelectIndex(i)
				return m.activateSelected()
			}
		}
	}

	return false
}

func (m *Menu) handleMouse(mouse *tui.MouseEvent) bool {
	vh := m.viewportHeight()
	switch mouse.Action {
	case tui.MouseScroll:
		maxScroll := max(0, len(m.items)-vh)
		if mouse.Button == tui.MouseWheelUp && m.scrollTop > 0 {
			m.scrollTop--
			m.MarkDirty()
		} else if mouse.Button == tui.MouseWheelDown && m.scrollTop < maxScroll {
			m.scrollTop++
			m.MarkDirty()
		}
		return true
	case tui.MousePress:
		if mouse.Button != tui.MouseLeft {
			return false
		}
		pos := m.Position()
		relY := mouse.Y - pos.Y
		if m.hasBorder() {
			relY--
		} else if m.options.Title != "" || len(m.stack) > 0 {
			relY--
		}
		if relY < 0 || relY >= vh {
			return false
		}
		idx := m.scrollTop + relY
		if m.SelectIndex(idx) {
			return m.activateSelected()
		}
	}
	return false
}

func (m *Menu) titleText() string {
	sep := m.options.BreadcrumbSeparator
	if sep == "" {
		if m.theme.UnicodeEnabled() {
			sep = " › "
		} else {
			sep = " > "
		}
	}
	var parts []string
	if m.options.Title != "" {
		parts = append(parts, m.options.Title)
	}
	if boolOpt(m.options.ShowBreadcrumb, true) {
		for _, lvl := range m.stack {
			parts = append(parts, lvl.parent.Label)
		}
	}
	return strings.Join(parts, sep)
}

func (m *Menu) renderRow(it MenuItem, width int, selected bool) string {
	caps := m.theme.ColorCapabilities()
	colors := m.theme.CurrentTheme().Colors
	unicode := m.theme.UnicodeEnabled()

	if it.Separator {
		ch := "─"
		if !unicode {
			ch = "-"
		}
		line := strings.Repeat(ch, max(0, width))
		if caps > 0 {
			return tui.SetForegroundColor(colors.Border) + line + tui.Reset()
		}
		return line
	}

	prefix := "  "
	if selected {
		if unicode {
			prefix = "▸ "
		} else {
			prefix = "> "
		}
	}

	var left strings.Builder
	left.WriteString(prefix)
	if it.Icon != "" && m.options.ShowIcons {
		left.WriteString(it.Icon)
		left.WriteByte(' ')
	}
	left.WriteString(it.Label)
	if it.Description != "" && m.options.ShowDescriptions {
		left.WriteString(" - ")
		left.WriteString(it.Description)
	}

	right := ""
	if it.Shortcut != "" && boolOpt(m.options.ShowShortcuts, true) {
		right = "[" + it.Shortcut + "]"
	}
	if it.hasSubmenu() {
		arrow := " ›"
		if !unicode {
			arrow = " >"
		}
		right += arrow
	}

	availLeft := max(0, width-tui.VisibleLength(right))
	leftStr := tui.Truncate(left.String(), availLeft, "")
	gap := max(0, width-tui.VisibleLength(leftStr)-tui.VisibleLength(right))
	if right != "" && gap == 0 && availLeft > 0 {
		gap = 0
	}
	line := leftStr + strings.Repeat(" ", gap) + right

	if selected {
		if caps > 0 {
			return tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + tui.Fit(line, width) + tui.Reset()
		}
		return tui.Reverse() + tui.Fit(line, width) + tui.Reset()
	}
	if it.Disabled {
		if caps > 0 {
			return tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + tui.Fit(line, width) + tui.Reset()
		}
		return tui.Dim() + tui.Fit(line, width) + tui.Reset()
	}
	return tui.Fit(line, width)
}

// Render returns an exact Size().Width × Size().Height frame.
func (m *Menu) Render() string {
	defer m.MarkClean()
	size := m.Size()
	w, h := size.Width, size.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	m.ensureVisible()
	caps := m.theme.ColorCapabilities()
	colors := m.theme.CurrentTheme().Colors
	border := m.hasBorder() && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}
	vh := m.viewportHeight()

	var lines []string
	title := m.titleText()

	if border {
		chars := m.theme.EffectiveBorderChars(m.options.BorderStyle)
		bc := colors.Border
		if m.Focused() {
			bc = colors.Focus
		}
		bStart, bEnd := "", ""
		if caps > 0 {
			bStart = tui.SetForegroundColor(bc)
			bEnd = tui.Reset()
		}

		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if title != "" && innerW >= 2 {
			t := tui.Truncate(" "+title+" ", innerW, "")
			tw := tui.VisibleLength(t)
			padR := max(0, innerW-1-tw)
			padL := 1
			if innerW <= tw {
				padL = 0
				padR = 0
			}
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)

		for r := 0; r < vh; r++ {
			idx := m.scrollTop + r
			row := strings.Repeat(" ", innerW)
			if idx < len(m.items) {
				row = m.renderRow(m.items[idx], innerW, idx == m.selectedIndex)
			}
			lines = append(lines, bStart+chars.Vertical+bEnd+row+bStart+chars.Vertical+bEnd)
		}

		bottom := chars.BottomLeft + strings.Repeat(chars.Horizontal, innerW) + chars.BottomRight
		lines = append(lines, bStart+bottom+bEnd)
	} else {
		if title != "" {
			t := tui.Bold() + tui.Fit(title, innerW) + tui.Reset()
			lines = append(lines, t)
		}
		for r := 0; r < vh; r++ {
			idx := m.scrollTop + r
			if idx < len(m.items) {
				lines = append(lines, m.renderRow(m.items[idx], innerW, idx == m.selectedIndex))
			} else {
				lines = append(lines, strings.Repeat(" ", innerW))
			}
		}
	}

	return tui.FitFrame(lines, w, h)
}
