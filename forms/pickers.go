package forms

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/berkormanli/emir-go/tui"
)

// ---------------------------------------------------------------------------
// DatePicker (implements both forms.Field and tui.Component)
// ---------------------------------------------------------------------------

// DatePickerOptions configures a DatePicker field with calendar popup.
type DatePickerOptions struct {
	InitialDate *time.Time
	MinDate     *time.Time
	MaxDate     *time.Time
	StartMonday bool
	Required    bool
	Rules       []ValidationRule
}

// DatePicker is a YYYY-MM-DD date input with an expandable calendar grid.
type DatePicker struct {
	BaseField
	pos         tui.Position
	size        tui.Size
	visible     bool
	dirty       bool
	selected    *time.Time
	viewDate    time.Time
	minDate     *time.Time
	maxDate     *time.Time
	startMonday bool
	open        bool
	theme       *tui.ThemeManager
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// NewDatePicker creates a DatePicker control.
func NewDatePicker(name, label string, opts ...DatePickerOptions) *DatePicker {
	var cfg DatePickerOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	view := startOfDay(time.Now())
	var sel *time.Time
	initialStr := ""
	if cfg.InitialDate != nil {
		d := startOfDay(*cfg.InitialDate)
		sel = &d
		view = d
		initialStr = d.Format("2006-01-02")
	}
	return &DatePicker{
		BaseField:   NewBaseField(name, label, FieldDate, initialStr, cfg.Required, "YYYY-MM-DD", cfg.Rules),
		size:        tui.Size{Width: 30, Height: 10},
		visible:     true,
		dirty:       true,
		selected:    sel,
		viewDate:    view,
		minDate:     cfg.MinDate,
		maxDate:     cfg.MaxDate,
		startMonday: cfg.StartMonday,
		theme:       tui.DefaultThemeManager(),
	}
}

func (d *DatePicker) ID() string              { return d.name }
func (d *DatePicker) Position() tui.Position  { return d.pos }
func (d *DatePicker) SetPosition(p tui.Position) { d.pos = p; d.dirty = true }
func (d *DatePicker) Size() tui.Size          { return d.size }
func (d *DatePicker) SetSize(s tui.Size)      { d.size = s; d.dirty = true }
func (d *DatePicker) Visible() bool           { return d.visible }
func (d *DatePicker) SetVisible(v bool)       { d.visible = v; d.dirty = true }
func (d *DatePicker) Focusable() bool         { return !d.disabled }
func (d *DatePicker) IsDirty() bool           { return d.dirty }
func (d *DatePicker) MarkDirty()              { d.dirty = true }
func (d *DatePicker) MarkClean()              { d.dirty = false }
func (d *DatePicker) Destroy()                { d.Blur() }
func (d *DatePicker) IsOpen() bool            { return d.open }

func (d *DatePicker) Blur() {
	d.open = false
	d.BaseField.Blur()
}

func (d *DatePicker) SelectedDate() (time.Time, bool) {
	if d.selected == nil {
		return time.Time{}, false
	}
	return *d.selected, true
}

func (d *DatePicker) SetDate(t time.Time) {
	sd := startOfDay(t)
	if d.minDate != nil && sd.Before(startOfDay(*d.minDate)) {
		sd = startOfDay(*d.minDate)
	}
	if d.maxDate != nil && sd.After(startOfDay(*d.maxDate)) {
		sd = startOfDay(*d.maxDate)
	}
	d.selected = &sd
	d.viewDate = sd
	d.value = sd.Format("2006-01-02")
	d.errMsg = ""
	d.dirty = true
	d.notifyChange()
}

func (d *DatePicker) SetValue(v any) {
	switch x := v.(type) {
	case time.Time:
		d.SetDate(x)
	case string:
		if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(x)); err == nil {
			d.SetDate(parsed)
			return
		}
		d.BaseField.SetValue(x)
	default:
		d.BaseField.SetValue(v)
	}
}

func (d *DatePicker) WantsKey(ev tui.InputEvent) bool {
	if !d.open || ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "up", "down", "left", "right", "pageup", "pagedown", "home", "enter", "space", " ", "escape":
		return true
	}
	return false
}

func (d *DatePicker) HandleInput(ev tui.InputEvent) bool {
	if d.disabled || ev.Type != tui.EventKey {
		return false
	}
	if !d.open {
		if ev.Key == "enter" || ev.Key == "down" || ev.Key == "space" || ev.Key == " " {
			d.open = true
			d.dirty = true
			return true
		}
		return false
	}

	switch ev.Key {
	case "escape":
		d.open = false
		d.dirty = true
		return true
	case "left":
		d.viewDate = d.viewDate.AddDate(0, 0, -1)
		d.dirty = true
		return true
	case "right":
		d.viewDate = d.viewDate.AddDate(0, 0, 1)
		d.dirty = true
		return true
	case "up":
		d.viewDate = d.viewDate.AddDate(0, 0, -7)
		d.dirty = true
		return true
	case "down":
		d.viewDate = d.viewDate.AddDate(0, 0, 7)
		d.dirty = true
		return true
	case "pageup":
		if ev.Shift {
			d.viewDate = d.viewDate.AddDate(-1, 0, 0)
		} else {
			d.viewDate = d.viewDate.AddDate(0, -1, 0)
		}
		d.dirty = true
		return true
	case "pagedown":
		if ev.Shift {
			d.viewDate = d.viewDate.AddDate(1, 0, 0)
		} else {
			d.viewDate = d.viewDate.AddDate(0, 1, 0)
		}
		d.dirty = true
		return true
	case "home":
		d.viewDate = startOfDay(time.Now())
		d.dirty = true
		return true
	case "enter", "space", " ":
		d.SetDate(d.viewDate)
		d.open = false
		return true
	}
	return false
}

func (d *DatePicker) RenderHeight() int {
	if d.open {
		return 9
	}
	return 1
}

func (d *DatePicker) RenderField(width int, focused bool) []string {
	display := ""
	if d.selected != nil {
		display = d.selected.Format("2006-01-02")
	}
	lines := []string{renderTextBox(display, d.placeholder, width, focused, d.disabled, d.theme)}
	if !d.open {
		return lines
	}

	caps := d.theme.ColorCapabilities()
	colors := d.theme.CurrentTheme().Colors
	header := fmt.Sprintf(" %s %d", d.viewDate.Month().String(), d.viewDate.Year())
	lines = append(lines, tui.Bold()+tui.Fit(header, width)+tui.Reset())

	dayHdr := " Su Mo Tu We Th Fr Sa"
	if d.startMonday {
		dayHdr = " Mo Tu We Th Fr Sa Su"
	}
	lines = append(lines, tui.Fit(dayHdr, width))

	first := time.Date(d.viewDate.Year(), d.viewDate.Month(), 1, 0, 0, 0, 0, time.Local)
	daysInMonth := time.Date(d.viewDate.Year(), d.viewDate.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
	offset := int(first.Weekday())
	if d.startMonday {
		offset = (offset + 6) % 7
	}

	day := 1
	for week := 0; week < 6 && day <= daysInMonth; week++ {
		var row strings.Builder
		row.WriteByte(' ')
		for dow := 0; dow < 7; dow++ {
			if (week == 0 && dow < offset) || day > daysInMonth {
				row.WriteString("   ")
				continue
			}
			cell := fmt.Sprintf("%2d", day)
			if day == d.viewDate.Day() {
				if caps > 0 {
					cell = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + cell + tui.Reset()
				} else {
					cell = tui.Reverse() + cell + tui.Reset()
				}
			}
			row.WriteString(cell + " ")
			day++
		}
		lines = append(lines, tui.Fit(row.String(), width))
	}
	return lines
}

func (d *DatePicker) Render() string {
	defer d.MarkClean()
	return tui.FitFrame(d.RenderField(d.size.Width, d.focused), d.size.Width, d.size.Height)
}

// ---------------------------------------------------------------------------
// ColorPicker (implements both forms.Field and tui.Component)
// ---------------------------------------------------------------------------

// ColorValue represents an RGB color.
type ColorValue struct {
	R uint8
	G uint8
	B uint8
}

// Hex formats ColorValue as "#RRGGBB".
func (c ColorValue) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// ColorPickerOptions configures a ColorPicker field.
type ColorPickerOptions struct {
	InitialHex   string
	PresetColors []string
	Required     bool
	Rules        []ValidationRule
}

var defaultPresetHexColors = []string{
	"#FF0000", "#FF8000", "#FFFF00", "#80FF00",
	"#00FF00", "#00FF80", "#00FFFF", "#0080FF",
	"#0000FF", "#8000FF", "#FF00FF", "#FFFFFF",
	"#C0C0C0", "#808080", "#404040", "#000000",
}

// ColorPicker lets users choose a color from preset hex swatches or enter a hex value.
type ColorPicker struct {
	BaseField
	pos       tui.Position
	size      tui.Size
	visible   bool
	dirty     bool
	color     ColorValue
	presets   []string
	selected  int
	theme     *tui.ThemeManager
}

// NewColorPicker creates a ColorPicker control.
func NewColorPicker(name, label string, opts ...ColorPickerOptions) *ColorPicker {
	var cfg ColorPickerOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	presets := slices.Clone(cfg.PresetColors)
	if len(presets) == 0 {
		presets = slices.Clone(defaultPresetHexColors)
	}
	cp := &ColorPicker{
		BaseField: NewBaseField(name, label, FieldColor, "#0080FF", cfg.Required, "#RRGGBB", cfg.Rules),
		size:      tui.Size{Width: 36, Height: 6},
		visible:   true,
		dirty:     true,
		presets:   presets,
		selected:  7,
		theme:     tui.DefaultThemeManager(),
	}
	if cfg.InitialHex != "" {
		_ = cp.SetHex(cfg.InitialHex)
	} else if len(presets) > 0 {
		_ = cp.SetHex(presets[min(cp.selected, len(presets)-1)])
	}
	return cp
}

func (c *ColorPicker) ID() string              { return c.name }
func (c *ColorPicker) Position() tui.Position  { return c.pos }
func (c *ColorPicker) SetPosition(p tui.Position) { c.pos = p; c.dirty = true }
func (c *ColorPicker) Size() tui.Size          { return c.size }
func (c *ColorPicker) SetSize(s tui.Size)      { c.size = s; c.dirty = true }
func (c *ColorPicker) Visible() bool           { return c.visible }
func (c *ColorPicker) SetVisible(v bool)       { c.visible = v; c.dirty = true }
func (c *ColorPicker) Focusable() bool         { return !c.disabled }
func (c *ColorPicker) IsDirty() bool           { return c.dirty }
func (c *ColorPicker) MarkDirty()              { c.dirty = true }
func (c *ColorPicker) MarkClean()              { c.dirty = false }
func (c *ColorPicker) Destroy()                { c.Blur() }

func (c *ColorPicker) SelectedColor() ColorValue { return c.color }
func (c *ColorPicker) Hex() string               { return c.color.Hex() }

func parseHexColor(s string) (ColorValue, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(clean) == 3 {
		clean = string([]byte{clean[0], clean[0], clean[1], clean[1], clean[2], clean[2]})
	}
	if len(clean) != 6 {
		return ColorValue{}, fmt.Errorf("invalid hex color: %q", s)
	}
	v, err := strconv.ParseUint(clean, 16, 32)
	if err != nil {
		return ColorValue{}, fmt.Errorf("invalid hex color: %q", s)
	}
	return ColorValue{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
	}, nil
}

func (c *ColorPicker) SetHex(hex string) error {
	cv, err := parseHexColor(hex)
	if err != nil {
		return err
	}
	c.color = cv
	upper := cv.Hex()
	c.value = upper
	for i, p := range c.presets {
		if strings.EqualFold(p, upper) {
			c.selected = i
			break
		}
	}
	c.errMsg = ""
	c.dirty = true
	c.notifyChange()
	return nil
}

func (c *ColorPicker) SetValue(v any) {
	switch x := v.(type) {
	case ColorValue:
		c.color = x
		c.value = x.Hex()
	case string:
		if err := c.SetHex(x); err != nil {
			c.BaseField.SetValue(x)
		}
	default:
		c.BaseField.SetValue(v)
	}
}

func (c *ColorPicker) WantsKey(ev tui.InputEvent) bool {
	return ev.Type == tui.EventKey && (ev.Key == "left" || ev.Key == "right" || ev.Key == "up" || ev.Key == "down")
}

func (c *ColorPicker) HandleInput(ev tui.InputEvent) bool {
	if c.disabled || ev.Type != tui.EventKey || len(c.presets) == 0 {
		return false
	}
	const cols = 8
	switch ev.Key {
	case "left":
		c.selected = (c.selected - 1 + len(c.presets)) % len(c.presets)
		_ = c.SetHex(c.presets[c.selected])
		return true
	case "right":
		c.selected = (c.selected + 1) % len(c.presets)
		_ = c.SetHex(c.presets[c.selected])
		return true
	case "up":
		c.selected = (c.selected - cols + len(c.presets)) % len(c.presets)
		_ = c.SetHex(c.presets[c.selected])
		return true
	case "down":
		c.selected = (c.selected + cols) % len(c.presets)
		_ = c.SetHex(c.presets[c.selected])
		return true
	}
	return false
}

func (c *ColorPicker) RenderHeight() int {
	rows := (len(c.presets) + 7) / 8
	return max(2, 1+rows)
}

func (c *ColorPicker) RenderField(width int, focused bool) []string {
	caps := c.theme.ColorCapabilities()
	uni := c.theme.UnicodeEnabled()
	swatch := "██"
	if !uni {
		swatch = "##"
	}
	preview := swatch
	if caps >= 256 {
		preview = tui.SetForegroundColorRGB(int(c.color.R), int(c.color.G), int(c.color.B)) + swatch + tui.Reset()
	}
	lines := []string{tui.Fit(fmt.Sprintf("%s %s (r:%d g:%d b:%d)", preview, c.color.Hex(), c.color.R, c.color.G, c.color.B), width)}

	const cols = 8
	for start := 0; start < len(c.presets); start += cols {
		var row strings.Builder
		for i := start; i < start+cols && i < len(c.presets); i++ {
			cv, _ := parseHexColor(c.presets[i])
			cell := swatch
			if caps >= 256 {
				cell = tui.SetForegroundColorRGB(int(cv.R), int(cv.G), int(cv.B)) + swatch + tui.Reset()
			}
			if focused && i == c.selected {
				row.WriteString("[" + cell + "]")
			} else {
				row.WriteString(" " + cell + " ")
			}
		}
		lines = append(lines, tui.Fit(row.String(), width))
	}
	return lines
}

func (c *ColorPicker) Render() string {
	defer c.MarkClean()
	return tui.FitFrame(c.RenderField(c.size.Width, c.focused), c.size.Width, c.size.Height)
}
