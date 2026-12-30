package forms

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// ---------------------------------------------------------------------------
// TextInput
// ---------------------------------------------------------------------------

// TextInputOptions configures a TextInput field.
type TextInputOptions struct {
	DefaultValue string
	Placeholder  string
	Required     bool
	MaxLength    int
	Rules        []ValidationRule
}

// TextInput is a single-line text input field with cursor navigation and paste.
type TextInput struct {
	BaseField
	runes     []rune
	cursor    int
	maxLength int
	theme     *tui.ThemeManager
}

// NewTextInput creates a TextInput field.
func NewTextInput(name, label string, opts ...TextInputOptions) *TextInput {
	var cfg TextInputOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	rs := []rune(cfg.DefaultValue)
	return &TextInput{
		BaseField: NewBaseField(name, label, FieldText, cfg.DefaultValue, cfg.Required, cfg.Placeholder, cfg.Rules),
		runes:     rs,
		cursor:    len(rs),
		maxLength: cfg.MaxLength,
		theme:     tui.DefaultThemeManager(),
	}
}

func (t *TextInput) SetValue(v any) {
	s := ""
	if v != nil {
		s = fmt.Sprint(v)
	}
	if t.maxLength > 0 && len([]rune(s)) > t.maxLength {
		s = string([]rune(s)[:t.maxLength])
	}
	t.runes = []rune(s)
	t.cursor = len(t.runes)
	t.BaseField.SetValue(s)
}

func (t *TextInput) HandleInput(ev tui.InputEvent) bool {
	if t.disabled {
		return false
	}
	if ev.Type == tui.EventPaste {
		clean := strings.ReplaceAll(strings.ReplaceAll(ev.Text, "\r", ""), "\n", " ")
		for _, r := range clean {
			if t.maxLength > 0 && len(t.runes) >= t.maxLength {
				break
			}
			t.runes = slices.Insert(t.runes, t.cursor, r)
			t.cursor++
		}
		t.value = string(t.runes)
		t.errMsg = ""
		t.notifyChange()
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}

	switch ev.Key {
	case "left":
		if t.cursor > 0 {
			t.cursor--
		}
		return true
	case "right":
		if t.cursor < len(t.runes) {
			t.cursor++
		}
		return true
	case "home":
		t.cursor = 0
		return true
	case "end":
		t.cursor = len(t.runes)
		return true
	case "backspace":
		if t.cursor > 0 {
			t.runes = slices.Delete(t.runes, t.cursor-1, t.cursor)
			t.cursor--
			t.value = string(t.runes)
			t.errMsg = ""
			t.notifyChange()
		}
		return true
	case "delete":
		if t.cursor < len(t.runes) {
			t.runes = slices.Delete(t.runes, t.cursor, t.cursor+1)
			t.value = string(t.runes)
			t.errMsg = ""
			t.notifyChange()
		}
		return true
	case "space":
		if t.maxLength == 0 || len(t.runes) < t.maxLength {
			t.runes = slices.Insert(t.runes, t.cursor, ' ')
			t.cursor++
			t.value = string(t.runes)
			t.errMsg = ""
			t.notifyChange()
		}
		return true
	}
	if !ev.Ctrl && !ev.Alt && len([]rune(ev.Key)) == 1 {
		if t.maxLength == 0 || len(t.runes) < t.maxLength {
			r := []rune(ev.Key)[0]
			t.runes = slices.Insert(t.runes, t.cursor, r)
			t.cursor++
			t.value = string(t.runes)
			t.errMsg = ""
			t.notifyChange()
		}
		return true
	}
	return false
}

func (t *TextInput) RenderField(width int, focused bool) []string {
	return []string{renderTextBox(string(t.runes), t.placeholder, width, focused, t.disabled, t.theme)}
}

func renderTextBox(val, placeholder string, width int, focused, disabled bool, tm *tui.ThemeManager) string {
	if width <= 0 {
		return ""
	}
	innerW := max(0, width-2)
	caps := tm.ColorCapabilities()
	colors := tm.CurrentTheme().Colors
	text := val
	dimPlaceholder := false
	if text == "" && placeholder != "" && !focused {
		text = placeholder
		dimPlaceholder = true
	} else if focused {
		text = val + "_"
	}
	content := tui.Fit(text, innerW)
	if caps > 0 {
		switch {
		case disabled:
			content = tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + content + tui.Reset()
		case focused:
			content = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + content + tui.Reset()
		case dimPlaceholder:
			content = tui.Dim() + tui.SetForegroundColor(colors.TextSecondary) + content + tui.Reset()
		}
	}
	return "[" + content + "]"
}

// ---------------------------------------------------------------------------
// PasswordInput
// ---------------------------------------------------------------------------

// PasswordInputOptions configures a PasswordInput field.
type PasswordInputOptions struct {
	DefaultValue string
	Placeholder  string
	Required     bool
	MaxLength    int
	MaskChar     rune
	AllowReveal  bool
	Rules        []ValidationRule
}

// PasswordInput masks entered text and optionally toggles reveal via Ctrl+R.
type PasswordInput struct {
	*TextInput
	maskChar    rune
	allowReveal bool
	revealed    bool
}

// NewPasswordInput creates a PasswordInput field.
func NewPasswordInput(name, label string, opts ...PasswordInputOptions) *PasswordInput {
	var cfg PasswordInputOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	ti := NewTextInput(name, label, TextInputOptions{
		DefaultValue: cfg.DefaultValue,
		Placeholder:  cfg.Placeholder,
		Required:     cfg.Required,
		MaxLength:    cfg.MaxLength,
		Rules:        cfg.Rules,
	})
	ti.fieldType = FieldPassword
	mask := cfg.MaskChar
	if mask == 0 {
		mask = '•'
	}
	return &PasswordInput{
		TextInput:   ti,
		maskChar:    mask,
		allowReveal: cfg.AllowReveal,
	}
}

func (p *PasswordInput) HandleInput(ev tui.InputEvent) bool {
	if p.disabled {
		return false
	}
	if p.allowReveal && ev.Type == tui.EventKey && ev.Ctrl && ev.Key == "r" {
		p.revealed = !p.revealed
		return true
	}
	return p.TextInput.HandleInput(ev)
}

func (p *PasswordInput) RenderField(width int, focused bool) []string {
	display := string(p.runes)
	if !p.revealed && len(p.runes) > 0 {
		mc := p.maskChar
		if !p.theme.UnicodeEnabled() && mc > 127 {
			mc = '*'
		}
		display = strings.Repeat(string(mc), len(p.runes))
	}
	return []string{renderTextBox(display, p.placeholder, width, focused, p.disabled, p.theme)}
}

// ---------------------------------------------------------------------------
// NumberInput
// ---------------------------------------------------------------------------

// NumberInputOptions configures a NumberInput field.
type NumberInputOptions struct {
	DefaultValue float64
	HasDefault   bool
	Placeholder  string
	Required     bool
	Min          *float64
	Max          *float64
	Step         float64
	IntegerOnly  bool
	Rules        []ValidationRule
}

// NumberInput accepts numeric input with optional min/max bounds and up/down stepping.
type NumberInput struct {
	BaseField
	raw         string
	cursor      int
	min         *float64
	max         *float64
	step        float64
	integerOnly bool
	theme       *tui.ThemeManager
}

// NewNumberInput creates a NumberInput field.
func NewNumberInput(name, label string, opts ...NumberInputOptions) *NumberInput {
	var cfg NumberInputOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	step := cfg.Step
	if step == 0 {
		step = 1
	}
	raw := ""
	var initial any = ""
	if cfg.HasDefault || cfg.DefaultValue != 0 {
		if cfg.IntegerOnly {
			raw = strconv.Itoa(int(cfg.DefaultValue))
			initial = int(cfg.DefaultValue)
		} else {
			raw = strconv.FormatFloat(cfg.DefaultValue, 'f', -1, 64)
			initial = cfg.DefaultValue
		}
	}
	return &NumberInput{
		BaseField:   NewBaseField(name, label, FieldNumber, initial, cfg.Required, cfg.Placeholder, cfg.Rules),
		raw:         raw,
		cursor:      len(raw),
		min:         cfg.Min,
		max:         cfg.Max,
		step:        step,
		integerOnly: cfg.IntegerOnly,
		theme:       tui.DefaultThemeManager(),
	}
}

// FloatValue parses and returns the current numeric value.
func (n *NumberInput) FloatValue() (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(n.raw), 64)
}

// IntValue parses and returns the current integer value.
func (n *NumberInput) IntValue() (int, error) {
	return strconv.Atoi(strings.TrimSpace(n.raw))
}

func (n *NumberInput) SetValue(v any) {
	switch x := v.(type) {
	case int:
		n.raw = strconv.Itoa(x)
		n.value = x
	case float64:
		if n.integerOnly {
			n.raw = strconv.Itoa(int(x))
			n.value = int(x)
		} else {
			n.raw = strconv.FormatFloat(x, 'f', -1, 64)
			n.value = x
		}
	case string:
		n.raw = x
		n.syncParsed()
	case nil:
		n.raw = ""
		n.value = ""
	default:
		n.raw = fmt.Sprint(x)
		n.syncParsed()
	}
	n.cursor = len(n.raw)
	n.errMsg = ""
}

func (n *NumberInput) syncParsed() {
	if strings.TrimSpace(n.raw) == "" {
		n.value = ""
		return
	}
	if n.integerOnly {
		if iv, err := strconv.Atoi(strings.TrimSpace(n.raw)); err == nil {
			n.value = iv
			return
		}
	}
	if fv, err := strconv.ParseFloat(strings.TrimSpace(n.raw), 64); err == nil {
		n.value = fv
		return
	}
	n.value = n.raw
}

func (n *NumberInput) Validate() tui.ValidationState {
	trimmed := strings.TrimSpace(n.raw)
	if trimmed == "" {
		return n.BaseField.Validate()
	}
	var val float64
	var err error
	if n.integerOnly {
		var iv int
		iv, err = strconv.Atoi(trimmed)
		val = float64(iv)
	} else {
		val, err = strconv.ParseFloat(trimmed, 64)
	}
	if err != nil {
		msg := fmt.Sprintf("%s must be a valid number", n.label)
		n.errMsg = msg
		return tui.ValidationState{Valid: false, Errors: []string{msg}}
	}
	if n.min != nil && val < *n.min {
		msg := fmt.Sprintf("%s must be >= %v", n.label, *n.min)
		n.errMsg = msg
		return tui.ValidationState{Valid: false, Errors: []string{msg}}
	}
	if n.max != nil && val > *n.max {
		msg := fmt.Sprintf("%s must be <= %v", n.label, *n.max)
		n.errMsg = msg
		return tui.ValidationState{Valid: false, Errors: []string{msg}}
	}
	return n.BaseField.Validate()
}

func (n *NumberInput) adjust(delta float64) {
	cur, err := strconv.ParseFloat(strings.TrimSpace(n.raw), 64)
	if err != nil {
		cur = 0
	}
	next := cur + delta
	if n.min != nil && next < *n.min {
		next = *n.min
	}
	if n.max != nil && next > *n.max {
		next = *n.max
	}
	n.SetValue(next)
	n.notifyChange()
}

func (n *NumberInput) HandleInput(ev tui.InputEvent) bool {
	if n.disabled || ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "up":
		n.adjust(n.step)
		return true
	case "down":
		n.adjust(-n.step)
		return true
	case "left":
		if n.cursor > 0 {
			n.cursor--
		}
		return true
	case "right":
		if n.cursor < len(n.raw) {
			n.cursor++
		}
		return true
	case "backspace":
		if n.cursor > 0 {
			n.raw = n.raw[:n.cursor-1] + n.raw[n.cursor:]
			n.cursor--
			n.syncParsed()
			n.errMsg = ""
			n.notifyChange()
		}
		return true
	case "delete":
		if n.cursor < len(n.raw) {
			n.raw = n.raw[:n.cursor] + n.raw[n.cursor+1:]
			n.syncParsed()
			n.errMsg = ""
			n.notifyChange()
		}
		return true
	}
	if !ev.Ctrl && !ev.Alt && len(ev.Key) == 1 {
		ch := ev.Key[0]
		allowed := (ch >= '0' && ch <= '9') ||
			(ch == '-' && n.cursor == 0 && !strings.Contains(n.raw, "-")) ||
			(ch == '.' && !n.integerOnly && !strings.Contains(n.raw, "."))
		if allowed {
			n.raw = n.raw[:n.cursor] + ev.Key + n.raw[n.cursor:]
			n.cursor++
			n.syncParsed()
			n.errMsg = ""
			n.notifyChange()
			return true
		}
	}
	return false
}

func (n *NumberInput) RenderField(width int, focused bool) []string {
	return []string{renderTextBox(n.raw, n.placeholder, width, focused, n.disabled, n.theme)}
}

// ---------------------------------------------------------------------------
// SelectField
// ---------------------------------------------------------------------------

// SelectOption represents one choice in a SelectField.
type SelectOption struct {
	Label string
	Value any
}

// SelectFieldOptions configures a SelectField.
type SelectFieldOptions struct {
	Options      []SelectOption
	DefaultIndex int
	Required     bool
	Rules        []ValidationRule
}

// SelectField is a dropdown selector that expands on Enter/Space/Down and
// captures navigation keys via WantsKey while open.
type SelectField struct {
	BaseField
	options   []SelectOption
	selected  int
	highlight int
	open      bool
	theme     *tui.ThemeManager
}

// NewSelectField creates a SelectField with the given options.
func NewSelectField(name, label string, options []SelectOption, opts ...SelectFieldOptions) *SelectField {
	var cfg SelectFieldOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if len(options) == 0 && len(cfg.Options) > 0 {
		options = cfg.Options
	}
	cloned := slices.Clone(options)
	sel := cfg.DefaultIndex
	if sel < 0 || sel >= len(cloned) {
		sel = 0
	}
	var initial any
	if len(cloned) > 0 {
		initial = cloned[sel].Value
	}
	return &SelectField{
		BaseField: NewBaseField(name, label, FieldSelect, initial, cfg.Required, "", cfg.Rules),
		options:   cloned,
		selected:  sel,
		highlight: sel,
		theme:     tui.DefaultThemeManager(),
	}
}

// IsOpen reports whether the dropdown list is currently expanded.
func (s *SelectField) IsOpen() bool { return s.open }

func (s *SelectField) Blur() {
	s.open = false
	s.BaseField.Blur()
}

func (s *SelectField) SetValue(v any) {
	for i, opt := range s.options {
		if opt.Value == v {
			s.selected = i
			s.highlight = i
			s.BaseField.SetValue(v)
			return
		}
	}
	s.BaseField.SetValue(v)
}

func (s *SelectField) WantsKey(ev tui.InputEvent) bool {
	if !s.open || ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "up", "down", "enter", "escape", "space", " ", "tab":
		return true
	}
	return false
}

func (s *SelectField) HandleInput(ev tui.InputEvent) bool {
	if s.disabled || ev.Type != tui.EventKey || len(s.options) == 0 {
		return false
	}
	if s.open {
		switch ev.Key {
		case "up":
			s.highlight = (s.highlight - 1 + len(s.options)) % len(s.options)
			return true
		case "down":
			s.highlight = (s.highlight + 1) % len(s.options)
			return true
		case "enter", "space", " ":
			s.selected = s.highlight
			s.value = s.options[s.selected].Value
			s.open = false
			s.errMsg = ""
			s.notifyChange()
			return true
		case "escape", "tab":
			s.open = false
			s.highlight = s.selected
			return true
		}
		return false
	}

	switch ev.Key {
	case "enter", "space", " ":
		s.open = true
		s.highlight = s.selected
		return true
	case "left":
		s.selected = (s.selected - 1 + len(s.options)) % len(s.options)
		s.highlight = s.selected
		s.value = s.options[s.selected].Value
		s.errMsg = ""
		s.notifyChange()
		return true
	case "right":
		s.selected = (s.selected + 1) % len(s.options)
		s.highlight = s.selected
		s.value = s.options[s.selected].Value
		s.errMsg = ""
		s.notifyChange()
		return true
	}
	return false
}

func (s *SelectField) RenderHeight() int {
	if s.open {
		return 1 + len(s.options)
	}
	return 1
}

func (s *SelectField) RenderField(width int, focused bool) []string {
	arrow := " ▾"
	if !s.theme.UnicodeEnabled() {
		arrow = " v"
	}
	if s.open {
		arrow = " ▴"
		if !s.theme.UnicodeEnabled() {
			arrow = " ^"
		}
	}
	label := ""
	if s.selected >= 0 && s.selected < len(s.options) {
		label = s.options[s.selected].Label
	}
	innerW := max(0, width-2-tui.VisibleLength(arrow))
	head := tui.Fit(label, innerW) + arrow
	caps := s.theme.ColorCapabilities()
	colors := s.theme.CurrentTheme().Colors
	if caps > 0 {
		if focused {
			head = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + head + tui.Reset()
		} else if s.disabled {
			head = tui.Dim() + head + tui.Reset()
		}
	}
	lines := []string{"[" + head + "]"}
	if s.open {
		for i, opt := range s.options {
			prefix := "  "
			if i == s.highlight {
				prefix = "> "
			}
			row := tui.Fit(prefix+opt.Label, max(0, width-2))
			if i == s.highlight && caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
			}
			lines = append(lines, " "+row+" ")
		}
	}
	return lines
}

// ---------------------------------------------------------------------------
// CheckboxField
// ---------------------------------------------------------------------------

// CheckboxFieldOptions configures a CheckboxField.
type CheckboxFieldOptions struct {
	Checked  bool
	Required bool
	Rules    []ValidationRule
}

// CheckboxField is a boolean toggle field.
type CheckboxField struct {
	BaseField
	checked bool
	theme   *tui.ThemeManager
}

// NewCheckboxField creates a CheckboxField.
func NewCheckboxField(name, label string, opts ...CheckboxFieldOptions) *CheckboxField {
	var cfg CheckboxFieldOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	return &CheckboxField{
		BaseField: NewBaseField(name, label, FieldCheckbox, cfg.Checked, cfg.Required, "", cfg.Rules),
		checked:   cfg.Checked,
		theme:     tui.DefaultThemeManager(),
	}
}

// Checked returns the boolean state.
func (c *CheckboxField) Checked() bool { return c.checked }

func (c *CheckboxField) SetValue(v any) {
	b, _ := v.(bool)
	c.checked = b
	c.BaseField.SetValue(b)
}

func (c *CheckboxField) HandleInput(ev tui.InputEvent) bool {
	if c.disabled || ev.Type != tui.EventKey {
		return false
	}
	if ev.Key == "space" || ev.Key == " " || ev.Key == "enter" {
		c.checked = !c.checked
		c.value = c.checked
		c.errMsg = ""
		c.notifyChange()
		return true
	}
	return false
}

func (c *CheckboxField) RenderField(width int, focused bool) []string {
	mark := " "
	if c.checked {
		if c.theme.UnicodeEnabled() {
			mark = "✓"
		} else {
			mark = "x"
		}
	}
	box := "[" + mark + "]"
	caps := c.theme.ColorCapabilities()
	colors := c.theme.CurrentTheme().Colors
	if caps > 0 && focused {
		box = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + box + tui.Reset()
	} else if caps > 0 && c.disabled {
		box = tui.Dim() + box + tui.Reset()
	}
	return []string{tui.Fit(box, width)}
}
