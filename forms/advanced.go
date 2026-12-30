package forms

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// ---------------------------------------------------------------------------
// TextArea (implements both forms.Field and tui.Component)
// ---------------------------------------------------------------------------

// TextAreaOptions configures a multi-line TextArea control.
type TextAreaOptions struct {
	DefaultValue    string
	Placeholder     string
	Required        bool
	ShowLineNumbers bool
	Height          int
	MaxLength       int
	Rules           []ValidationRule
}

// TextArea is a multi-line text input usable standalone as a tui.Component or
// inside a forms.Form.
type TextArea struct {
	BaseField
	pos             tui.Position
	size            tui.Size
	visible         bool
	dirty           bool
	lines           [][]rune
	cursorRow       int
	cursorCol       int
	scrollY         int
	showLineNumbers bool
	maxLength       int
	theme           *tui.ThemeManager
}

// NewTextArea creates a TextArea control.
func NewTextArea(name, label string, opts ...TextAreaOptions) *TextArea {
	var cfg TextAreaOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	h := cfg.Height
	if h <= 0 {
		h = 5
	}
	ta := &TextArea{
		BaseField:       NewBaseField(name, label, FieldTextArea, cfg.DefaultValue, cfg.Required, cfg.Placeholder, cfg.Rules),
		size:            tui.Size{Width: 40, Height: h},
		visible:         true,
		dirty:           true,
		showLineNumbers: cfg.ShowLineNumbers,
		maxLength:       cfg.MaxLength,
		theme:           tui.DefaultThemeManager(),
	}
	ta.setLinesFromString(cfg.DefaultValue)
	return ta
}

func (t *TextArea) ID() string              { return t.name }
func (t *TextArea) Position() tui.Position  { return t.pos }
func (t *TextArea) SetPosition(p tui.Position) { t.pos = p; t.dirty = true }
func (t *TextArea) Size() tui.Size          { return t.size }
func (t *TextArea) SetSize(s tui.Size)      { t.size = s; t.dirty = true }
func (t *TextArea) Visible() bool           { return t.visible }
func (t *TextArea) SetVisible(v bool)       { t.visible = v; t.dirty = true }
func (t *TextArea) Focusable() bool         { return !t.disabled }
func (t *TextArea) IsDirty() bool           { return t.dirty }
func (t *TextArea) MarkDirty()              { t.dirty = true }
func (t *TextArea) MarkClean()              { t.dirty = false }
func (t *TextArea) Destroy()                { t.Blur() }
func (t *TextArea) RenderHeight() int       { return max(1, t.size.Height) }

func (t *TextArea) setLinesFromString(s string) {
	parts := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	t.lines = make([][]rune, len(parts))
	for i, p := range parts {
		t.lines[i] = []rune(p)
	}
	t.cursorRow = len(t.lines) - 1
	t.cursorCol = len(t.lines[t.cursorRow])
	t.value = s
}

func (t *TextArea) SetValue(v any) {
	s := ""
	if v != nil {
		s = fmt.Sprint(v)
	}
	t.setLinesFromString(s)
	t.errMsg = ""
	t.dirty = true
}

func (t *TextArea) textValue() string {
	parts := make([]string, len(t.lines))
	for i, l := range t.lines {
		parts[i] = string(l)
	}
	return strings.Join(parts, "\n")
}

func (t *TextArea) totalRunes() int {
	n := max(0, len(t.lines)-1)
	for _, l := range t.lines {
		n += len(l)
	}
	return n
}

func (t *TextArea) WantsKey(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "enter", "up", "down", "left", "right", "home", "end", "backspace", "delete":
		return true
	}
	return false
}

func (t *TextArea) HandleInput(ev tui.InputEvent) bool {
	if t.disabled {
		return false
	}
	if ev.Type == tui.EventPaste {
		for _, r := range strings.ReplaceAll(ev.Text, "\r\n", "\n") {
			if t.maxLength > 0 && t.totalRunes() >= t.maxLength {
				break
			}
			if r == '\n' {
				t.insertNewline()
			} else {
				t.lines[t.cursorRow] = slices.Insert(t.lines[t.cursorRow], t.cursorCol, r)
				t.cursorCol++
			}
		}
		t.value = t.textValue()
		t.errMsg = ""
		t.dirty = true
		t.ensureVisible()
		t.notifyChange()
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}

	switch ev.Key {
	case "enter":
		if t.maxLength == 0 || t.totalRunes() < t.maxLength {
			t.insertNewline()
			t.value = t.textValue()
			t.errMsg = ""
			t.dirty = true
			t.ensureVisible()
			t.notifyChange()
		}
		return true
	case "up":
		if t.cursorRow > 0 {
			t.cursorRow--
			t.cursorCol = min(t.cursorCol, len(t.lines[t.cursorRow]))
			t.ensureVisible()
			t.dirty = true
		}
		return true
	case "down":
		if t.cursorRow < len(t.lines)-1 {
			t.cursorRow++
			t.cursorCol = min(t.cursorCol, len(t.lines[t.cursorRow]))
			t.ensureVisible()
			t.dirty = true
		}
		return true
	case "left":
		if t.cursorCol > 0 {
			t.cursorCol--
		} else if t.cursorRow > 0 {
			t.cursorRow--
			t.cursorCol = len(t.lines[t.cursorRow])
		}
		t.dirty = true
		return true
	case "right":
		if t.cursorCol < len(t.lines[t.cursorRow]) {
			t.cursorCol++
		} else if t.cursorRow < len(t.lines)-1 {
			t.cursorRow++
			t.cursorCol = 0
		}
		t.dirty = true
		return true
	case "home":
		t.cursorCol = 0
		t.dirty = true
		return true
	case "end":
		t.cursorCol = len(t.lines[t.cursorRow])
		t.dirty = true
		return true
	case "backspace":
		if t.cursorCol > 0 {
			t.lines[t.cursorRow] = slices.Delete(t.lines[t.cursorRow], t.cursorCol-1, t.cursorCol)
			t.cursorCol--
		} else if t.cursorRow > 0 {
			prevLen := len(t.lines[t.cursorRow-1])
			t.lines[t.cursorRow-1] = append(t.lines[t.cursorRow-1], t.lines[t.cursorRow]...)
			t.lines = slices.Delete(t.lines, t.cursorRow, t.cursorRow+1)
			t.cursorRow--
			t.cursorCol = prevLen
		}
		t.value = t.textValue()
		t.errMsg = ""
		t.dirty = true
		t.ensureVisible()
		t.notifyChange()
		return true
	case "delete":
		if t.cursorCol < len(t.lines[t.cursorRow]) {
			t.lines[t.cursorRow] = slices.Delete(t.lines[t.cursorRow], t.cursorCol, t.cursorCol+1)
		} else if t.cursorRow < len(t.lines)-1 {
			t.lines[t.cursorRow] = append(t.lines[t.cursorRow], t.lines[t.cursorRow+1]...)
			t.lines = slices.Delete(t.lines, t.cursorRow+1, t.cursorRow+2)
		}
		t.value = t.textValue()
		t.errMsg = ""
		t.dirty = true
		t.notifyChange()
		return true
	case "space":
		if t.maxLength == 0 || t.totalRunes() < t.maxLength {
			t.lines[t.cursorRow] = slices.Insert(t.lines[t.cursorRow], t.cursorCol, ' ')
			t.cursorCol++
			t.value = t.textValue()
			t.errMsg = ""
			t.dirty = true
			t.notifyChange()
		}
		return true
	}
	if !ev.Ctrl && !ev.Alt && len([]rune(ev.Key)) == 1 {
		if t.maxLength == 0 || t.totalRunes() < t.maxLength {
			r := []rune(ev.Key)[0]
			t.lines[t.cursorRow] = slices.Insert(t.lines[t.cursorRow], t.cursorCol, r)
			t.cursorCol++
			t.value = t.textValue()
			t.errMsg = ""
			t.dirty = true
			t.notifyChange()
		}
		return true
	}
	return false
}

func (t *TextArea) insertNewline() {
	cur := t.lines[t.cursorRow]
	head := slices.Clone(cur[:t.cursorCol])
	tail := slices.Clone(cur[t.cursorCol:])
	t.lines[t.cursorRow] = head
	t.lines = slices.Insert(t.lines, t.cursorRow+1, tail)
	t.cursorRow++
	t.cursorCol = 0
}

func (t *TextArea) ensureVisible() {
	h := max(1, t.size.Height)
	if t.cursorRow < t.scrollY {
		t.scrollY = t.cursorRow
	} else if t.cursorRow >= t.scrollY+h {
		t.scrollY = t.cursorRow - h + 1
	}
}

func (t *TextArea) RenderField(width int, focused bool) []string {
	t.ensureVisible()
	h := max(1, t.size.Height)
	caps := t.theme.ColorCapabilities()
	colors := t.theme.CurrentTheme().Colors
	numW := 0
	if t.showLineNumbers {
		numW = 4
	}
	textW := max(1, width-numW-2)
	out := make([]string, h)
	empty := len(t.lines) == 1 && len(t.lines[0]) == 0
	for r := 0; r < h; r++ {
		idx := t.scrollY + r
		gutter := ""
		if t.showLineNumbers {
			if idx < len(t.lines) {
				gutter = fmt.Sprintf("%3d ", idx+1)
			} else {
				gutter = "    "
			}
			if caps > 0 {
				gutter = tui.Dim() + gutter + tui.Reset()
			}
		}
		txt := ""
		if empty && r == 0 && t.placeholder != "" && !focused {
			txt = t.placeholder
			if caps > 0 {
				txt = tui.Dim() + tui.Fit(txt, textW) + tui.Reset()
			}
		} else if idx < len(t.lines) {
			raw := string(t.lines[idx])
			if focused && idx == t.cursorRow {
				raw += "_"
			}
			txt = tui.Fit(raw, textW)
		} else {
			txt = strings.Repeat(" ", textW)
		}
		row := gutter + tui.Fit(txt, textW)
		if focused && caps > 0 && idx == t.cursorRow {
			row = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + tui.StripANSI(row) + tui.Reset()
		}
		out[r] = "│" + tui.Fit(row, max(0, width-2)) + "│"
	}
	return out
}

func (t *TextArea) Render() string {
	defer t.MarkClean()
	return tui.FitFrame(t.RenderField(t.size.Width, t.focused), t.size.Width, t.size.Height)
}

// ---------------------------------------------------------------------------
// MultiSelect (implements both forms.Field and tui.Component)
// ---------------------------------------------------------------------------

// MultiSelectOptions configures a MultiSelect control.
type MultiSelectOptions struct {
	Options         []SelectOption
	SelectedIndices []int
	Required        bool
	Rules           []ValidationRule
}

// MultiSelect lets users toggle multiple options using Space and arrow keys.
type MultiSelect struct {
	BaseField
	pos      tui.Position
	size     tui.Size
	visible  bool
	dirty    bool
	options  []SelectOption
	selected map[int]bool
	cursor   int
	theme    *tui.ThemeManager
}

// NewMultiSelect creates a MultiSelect control.
func NewMultiSelect(name, label string, options []SelectOption, opts ...MultiSelectOptions) *MultiSelect {
	var cfg MultiSelectOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if len(options) == 0 && len(cfg.Options) > 0 {
		options = cfg.Options
	}
	sel := make(map[int]bool)
	for _, idx := range cfg.SelectedIndices {
		if idx >= 0 && idx < len(options) {
			sel[idx] = true
		}
	}
	h := max(1, len(options))
	ms := &MultiSelect{
		BaseField: NewBaseField(name, label, FieldMultiSelect, nil, cfg.Required, "", cfg.Rules),
		size:      tui.Size{Width: 40, Height: h},
		visible:   true,
		dirty:     true,
		options:   slices.Clone(options),
		selected:  sel,
		theme:     tui.DefaultThemeManager(),
	}
	ms.syncValue()
	return ms
}

func (m *MultiSelect) ID() string              { return m.name }
func (m *MultiSelect) Position() tui.Position  { return m.pos }
func (m *MultiSelect) SetPosition(p tui.Position) { m.pos = p; m.dirty = true }
func (m *MultiSelect) Size() tui.Size          { return m.size }
func (m *MultiSelect) SetSize(s tui.Size)      { m.size = s; m.dirty = true }
func (m *MultiSelect) Visible() bool           { return m.visible }
func (m *MultiSelect) SetVisible(v bool)       { m.visible = v; m.dirty = true }
func (m *MultiSelect) Focusable() bool         { return !m.disabled }
func (m *MultiSelect) IsDirty() bool           { return m.dirty }
func (m *MultiSelect) MarkDirty()              { m.dirty = true }
func (m *MultiSelect) MarkClean()              { m.dirty = false }
func (m *MultiSelect) Destroy()                { m.Blur() }
func (m *MultiSelect) RenderHeight() int       { return max(1, len(m.options)) }

func (m *MultiSelect) SelectedIndices() []int {
	var out []int
	for i := range m.options {
		if m.selected[i] {
			out = append(out, i)
		}
	}
	return out
}

func (m *MultiSelect) SelectedValues() []any {
	var out []any
	for i, opt := range m.options {
		if m.selected[i] {
			out = append(out, opt.Value)
		}
	}
	return out
}

func (m *MultiSelect) syncValue() {
	m.value = m.SelectedValues()
}

func (m *MultiSelect) Validate() tui.ValidationState {
	if m.required && len(m.SelectedIndices()) == 0 {
		msg := fmt.Sprintf("%s requires at least one selection", m.label)
		m.errMsg = msg
		return tui.ValidationState{Valid: false, Errors: []string{msg}}
	}
	return m.BaseField.Validate()
}

func (m *MultiSelect) WantsKey(ev tui.InputEvent) bool {
	return ev.Type == tui.EventKey && (ev.Key == "up" || ev.Key == "down" || ev.Key == "space" || ev.Key == " ")
}

func (m *MultiSelect) HandleInput(ev tui.InputEvent) bool {
	if m.disabled || ev.Type != tui.EventKey || len(m.options) == 0 {
		return false
	}
	switch ev.Key {
	case "up", "k":
		m.cursor = (m.cursor - 1 + len(m.options)) % len(m.options)
		m.dirty = true
		return true
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(m.options)
		m.dirty = true
		return true
	case "space", " ":
		if m.selected[m.cursor] {
			delete(m.selected, m.cursor)
		} else {
			m.selected[m.cursor] = true
		}
		m.syncValue()
		m.errMsg = ""
		m.dirty = true
		m.notifyChange()
		return true
	}
	return false
}

func (m *MultiSelect) RenderField(width int, focused bool) []string {
	caps := m.theme.ColorCapabilities()
	colors := m.theme.CurrentTheme().Colors
	uni := m.theme.UnicodeEnabled()
	out := make([]string, len(m.options))
	for i, opt := range m.options {
		mark := " "
		if m.selected[i] {
			if uni {
				mark = "✓"
			} else {
				mark = "x"
			}
		}
		row := tui.Fit(fmt.Sprintf("[%s] %s", mark, opt.Label), width)
		if focused && i == m.cursor {
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
			} else {
				row = tui.Reverse() + row + tui.Reset()
			}
		}
		out[i] = row
	}
	if len(out) == 0 {
		return []string{strings.Repeat(" ", max(0, width))}
	}
	return out
}

func (m *MultiSelect) Render() string {
	defer m.MarkClean()
	return tui.FitFrame(m.RenderField(m.size.Width, m.focused), m.size.Width, m.size.Height)
}

// ---------------------------------------------------------------------------
// Autocomplete (implements both forms.Field and tui.Component)
// ---------------------------------------------------------------------------

// AutocompleteOptions configures an Autocomplete input with filtered suggestions.
type AutocompleteOptions struct {
	Suggestions    []string
	DefaultValue   string
	Placeholder    string
	MaxSuggestions int
	Required       bool
	Rules          []ValidationRule
}

// Autocomplete is a text input displaying live-filtered suggestions.
type Autocomplete struct {
	*TextInput
	pos            tui.Position
	size           tui.Size
	visible        bool
	dirty          bool
	allSuggestions []string
	matches        []string
	highlight      int
	open           bool
	maxSuggestions int
}

// NewAutocomplete creates an Autocomplete control.
func NewAutocomplete(name, label string, suggestions []string, opts ...AutocompleteOptions) *Autocomplete {
	var cfg AutocompleteOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if len(suggestions) == 0 && len(cfg.Suggestions) > 0 {
		suggestions = cfg.Suggestions
	}
	maxSug := cfg.MaxSuggestions
	if maxSug <= 0 {
		maxSug = 5
	}
	ti := NewTextInput(name, label, TextInputOptions{
		DefaultValue: cfg.DefaultValue,
		Placeholder:  cfg.Placeholder,
		Required:     cfg.Required,
		Rules:        cfg.Rules,
	})
	ti.fieldType = FieldAutocomplete
	a := &Autocomplete{
		TextInput:      ti,
		size:           tui.Size{Width: 40, Height: 1 + maxSug},
		visible:        true,
		dirty:          true,
		allSuggestions: slices.Clone(suggestions),
		maxSuggestions: maxSug,
	}
	a.filterSuggestions()
	return a
}

func (a *Autocomplete) ID() string              { return a.name }
func (a *Autocomplete) Position() tui.Position  { return a.pos }
func (a *Autocomplete) SetPosition(p tui.Position) { a.pos = p; a.dirty = true }
func (a *Autocomplete) Size() tui.Size          { return a.size }
func (a *Autocomplete) SetSize(s tui.Size)      { a.size = s; a.dirty = true }
func (a *Autocomplete) Visible() bool           { return a.visible }
func (a *Autocomplete) SetVisible(v bool)       { a.visible = v; a.dirty = true }
func (a *Autocomplete) Focusable() bool         { return !a.disabled }
func (a *Autocomplete) IsDirty() bool           { return a.dirty }
func (a *Autocomplete) MarkDirty()              { a.dirty = true }
func (a *Autocomplete) MarkClean()              { a.dirty = false }
func (a *Autocomplete) Destroy()                { a.Blur() }
func (a *Autocomplete) IsOpen() bool            { return a.open && len(a.matches) > 0 }
func (a *Autocomplete) Matches() []string       { return slices.Clone(a.matches) }

func (a *Autocomplete) Blur() {
	a.open = false
	a.TextInput.Blur()
}

func (a *Autocomplete) filterSuggestions() {
	q := strings.ToLower(strings.TrimSpace(string(a.runes)))
	a.matches = a.matches[:0]
	for _, s := range a.allSuggestions {
		if q == "" || strings.Contains(strings.ToLower(s), q) {
			a.matches = append(a.matches, s)
			if len(a.matches) >= a.maxSuggestions {
				break
			}
		}
	}
	if a.highlight >= len(a.matches) {
		a.highlight = max(0, len(a.matches)-1)
	}
}

func (a *Autocomplete) WantsKey(ev tui.InputEvent) bool {
	if !a.IsOpen() || ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "up", "down", "enter", "escape", "tab":
		return true
	}
	return false
}

func (a *Autocomplete) HandleInput(ev tui.InputEvent) bool {
	if a.disabled {
		return false
	}
	if ev.Type == tui.EventKey && a.IsOpen() {
		switch ev.Key {
		case "up":
			a.highlight = (a.highlight - 1 + len(a.matches)) % len(a.matches)
			a.dirty = true
			return true
		case "down":
			a.highlight = (a.highlight + 1) % len(a.matches)
			a.dirty = true
			return true
		case "enter", "tab":
			a.SetValue(a.matches[a.highlight])
			a.open = false
			a.dirty = true
			a.notifyChange()
			return true
		case "escape":
			a.open = false
			a.dirty = true
			return true
		}
	}
	handled := a.TextInput.HandleInput(ev)
	if handled {
		a.filterSuggestions()
		a.open = len(a.matches) > 0
		a.dirty = true
	}
	return handled
}

func (a *Autocomplete) RenderHeight() int {
	if a.IsOpen() {
		return 1 + len(a.matches)
	}
	return 1
}

func (a *Autocomplete) RenderField(width int, focused bool) []string {
	lines := a.TextInput.RenderField(width, focused)
	if a.IsOpen() {
		caps := a.theme.ColorCapabilities()
		colors := a.theme.CurrentTheme().Colors
		for i, m := range a.matches {
			prefix := "  "
			if i == a.highlight {
				prefix = "> "
			}
			row := tui.Fit(prefix+m, max(0, width-2))
			if i == a.highlight {
				if caps > 0 {
					row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
				} else {
					row = tui.Reverse() + row + tui.Reset()
				}
			}
			lines = append(lines, " "+row+" ")
		}
	}
	return lines
}

func (a *Autocomplete) Render() string {
	defer a.MarkClean()
	return tui.FitFrame(a.RenderField(a.size.Width, a.focused), a.size.Width, a.size.Height)
}
