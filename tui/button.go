package tui

import "strings"

// ButtonVariant selects the visual emphasis of a Button.
type ButtonVariant string

const (
	ButtonDefault   ButtonVariant = "default"
	ButtonPrimary   ButtonVariant = "primary"
	ButtonSecondary ButtonVariant = "secondary"
	ButtonSuccess   ButtonVariant = "success"
	ButtonWarning   ButtonVariant = "warning"
	ButtonDanger    ButtonVariant = "danger"
	ButtonGhost     ButtonVariant = "ghost"
)

// ButtonOptions configures a Button component.
type ButtonOptions struct {
	Label    string
	Variant  ButtonVariant
	Disabled bool
	Icon     string
	Shortcut string
	Border   bool
	Align    TextAlign
	OnPress  func()
}

// Button is a focusable button supporting keyboard (Enter/Space) and mouse
// click activation.
type Button struct {
	BaseComponent
	label    string
	variant  ButtonVariant
	disabled bool
	icon     string
	shortcut string
	border   bool
	align    TextAlign
	onPress  func()
	theme    *ThemeManager
}

// NewButton creates a default Button with the given label.
func NewButton(id, label string, onPress func()) *Button {
	return NewButtonWithOptions(id, ButtonOptions{Label: label, OnPress: onPress})
}

// NewButtonWithOptions creates a Button with full configuration.
func NewButtonWithOptions(id string, opts ButtonOptions) *Button {
	if opts.Variant == "" {
		opts.Variant = ButtonDefault
	}
	if opts.Align == "" {
		opts.Align = TextAlignCenter
	}
	display := formatButtonLabel(opts.Icon, opts.Label, opts.Shortcut)
	pad := 4
	h := 1
	if opts.Border {
		pad = 6
		h = 3
	}
	size := Size{Width: max(4, VisibleLength(display)+pad), Height: h}
	b := &Button{
		BaseComponent: NewBaseComponent(id, Position{}, size),
		label:         opts.Label,
		variant:       opts.Variant,
		disabled:      opts.Disabled,
		icon:          opts.Icon,
		shortcut:      opts.Shortcut,
		border:        opts.Border,
		align:         opts.Align,
		onPress:       opts.OnPress,
		theme:         DefaultThemeManager(),
	}
	b.SetFocusable(!opts.Disabled)
	return b
}

func formatButtonLabel(icon, label, shortcut string) string {
	var parts []string
	if icon != "" {
		parts = append(parts, icon)
	}
	if label != "" {
		parts = append(parts, label)
	}
	if shortcut != "" {
		parts = append(parts, "("+shortcut+")")
	}
	return strings.Join(parts, " ")
}

// Press invokes the button's OnPress callback if enabled.
func (b *Button) Press() {
	if b.disabled {
		return
	}
	if b.onPress != nil {
		b.onPress()
	}
	b.MarkDirty()
}

// SetLabel updates the button label.
func (b *Button) SetLabel(label string) {
	b.label = label
	b.MarkDirty()
}

// Label returns the button label.
func (b *Button) Label() string { return b.label }

// SetDisabled enables or disables the button (disabling also blurs and
// removes focusability).
func (b *Button) SetDisabled(disabled bool) {
	b.disabled = disabled
	b.SetFocusable(!disabled)
	if disabled {
		b.Blur()
	}
	b.MarkDirty()
}

// Disabled reports whether the button is disabled.
func (b *Button) Disabled() bool { return b.disabled }

// SetVariant changes the button variant.
func (b *Button) SetVariant(v ButtonVariant) {
	b.variant = v
	b.MarkDirty()
}

// SetOnPress sets the click/activate callback.
func (b *Button) SetOnPress(fn func()) { b.onPress = fn }

// HandleInput activates the button on Enter, Space, or left mouse click.
func (b *Button) HandleInput(ev InputEvent) bool {
	if b.disabled {
		return false
	}
	if ev.Type == EventKey && !ev.Ctrl && !ev.Alt {
		if ev.Key == "enter" || ev.Key == "space" || ev.Key == " " {
			b.Press()
			return true
		}
	}
	if ev.Type == EventMouse && ev.Mouse != nil && ev.Mouse.Action == MousePress && ev.Mouse.Button == MouseLeft {
		b.Press()
		return true
	}
	return false
}

func (b *Button) variantColor(c ColorScheme) int {
	switch b.variant {
	case ButtonPrimary:
		return c.Primary
	case ButtonSecondary:
		return c.Secondary
	case ButtonSuccess:
		return c.Success
	case ButtonWarning:
		return c.Warning
	case ButtonDanger:
		return c.Error
	case ButtonGhost:
		return c.TextSecondary
	default:
		return c.TextPrimary
	}
}

// Render returns an exact Size().Width × Size().Height frame.
func (b *Button) Render() string {
	defer b.MarkClean()
	w := b.size.Width
	h := b.size.Height
	if w <= 0 || h <= 0 {
		return FitFrame(nil, w, h)
	}

	caps := b.theme.ColorCapabilities()
	colors := b.theme.CurrentTheme().Colors
	label := formatButtonLabel(b.icon, b.label, b.shortcut)

	var style strings.Builder
	switch {
	case b.disabled:
		style.WriteString(Dim())
		if caps > 0 {
			style.WriteString(SetForegroundColor(colors.TextDisabled))
		}
	case b.Focused():
		style.WriteString(Bold())
		if caps > 0 {
			style.WriteString(SetBackgroundColor(b.variantColor(colors)))
			style.WriteString(SetForegroundColor(colors.SelectionText))
		} else {
			style.WriteString(Reverse())
		}
	default:
		if b.variant != ButtonGhost {
			style.WriteString(Bold())
		}
		if caps > 0 {
			style.WriteString(SetForegroundColor(b.variantColor(colors)))
		}
	}

	prefix := style.String()
	suffix := ""
	if prefix != "" {
		suffix = Reset()
	}

	if b.border && w >= 2 && h >= 3 {
		chars := b.theme.EffectiveBorderChars(BorderSingle)
		innerW := w - 2
		bStyle := ""
		bReset := ""
		if caps > 0 {
			col := colors.Border
			if b.Focused() {
				col = colors.Focus
			}
			bStyle = SetForegroundColor(col)
			bReset = Reset()
		}
		lines := make([]string, h)
		lines[0] = bStyle + chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight + bReset
		mid := h / 2
		for r := 1; r < h-1; r++ {
			if r == mid {
				text := alignHorizontal(" "+Truncate(label, max(0, innerW-2), "")+" ", innerW, b.align)
				lines[r] = bStyle + chars.Vertical + bReset + prefix + text + suffix + bStyle + chars.Vertical + bReset
			} else {
				lines[r] = bStyle + chars.Vertical + bReset + strings.Repeat(" ", innerW) + bStyle + chars.Vertical + bReset
			}
		}
		lines[h-1] = bStyle + chars.BottomLeft + strings.Repeat(chars.Horizontal, innerW) + chars.BottomRight + bReset
		return FitFrame(lines, w, h)
	}

	inner := label
	if !b.border && w >= 4 {
		inner = "[ " + Truncate(label, w-4, "") + " ]"
		if b.Focused() {
			inner = "> " + Truncate(label, w-4, "") + " <"
		}
	}
	aligned := alignHorizontal(inner, w, b.align)
	lines := make([]string, h)
	mid := h / 2
	for r := 0; r < h; r++ {
		if r == mid {
			lines[r] = prefix + aligned + suffix
		} else {
			lines[r] = strings.Repeat(" ", w)
		}
	}
	return FitFrame(lines, w, h)
}
