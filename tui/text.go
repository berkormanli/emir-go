package tui

import "strings"

// TextAlign controls horizontal text alignment.
type TextAlign string

const (
	TextAlignLeft   TextAlign = "left"
	TextAlignCenter TextAlign = "center"
	TextAlignRight  TextAlign = "right"
)

// VerticalAlign controls vertical text alignment.
type VerticalAlign string

const (
	VAlignTop    VerticalAlign = "top"
	VAlignMiddle VerticalAlign = "middle"
	VAlignBottom VerticalAlign = "bottom"
)

// TextOptions configures a Text component.
type TextOptions struct {
	Text            string
	Align           TextAlign
	VerticalAlign   VerticalAlign
	Wrap            *bool
	Ellipsis        string
	Color           *int
	BackgroundColor *int
	Bold            bool
	Italic          bool
	Underline       bool
	Dim             bool
	Strikethrough   bool
	Padding         Insets
}

const defaultTextMaxWidth = 80

// Text is a non-focusable, styled, word-wrapped, ANSI-safe text component.
type Text struct {
	BaseComponent
	options TextOptions
	theme   *ThemeManager
}

// NewText creates a plain Text component sized to its content.
func NewText(id, text string) *Text {
	return NewTextWithOptions(id, TextOptions{Text: text})
}

// NewTextWithOptions creates a Text component with full styling options.
func NewTextWithOptions(id string, opts TextOptions) *Text {
	if opts.Align == "" {
		opts.Align = TextAlignLeft
	}
	if opts.VerticalAlign == "" {
		opts.VerticalAlign = VAlignTop
	}
	t := &Text{
		BaseComponent: NewBaseComponent(id, Position{}, measureTextSize(opts)),
		options:       opts,
		theme:         DefaultThemeManager(),
	}
	t.SetFocusable(false)
	return t
}

func measureTextSize(opts TextOptions) Size {
	paragraphs := strings.Split(opts.Text, "\n")
	maxLine := 0
	for _, p := range paragraphs {
		if l := VisibleLength(p); l > maxLine {
			maxLine = l
		}
	}
	contentW := max(1, min(defaultTextMaxWidth, maxLine))
	lines := paragraphs
	if boolOr(opts.Wrap, true) {
		lines = WrapText(opts.Text, contentW)
	}
	return Size{
		Width:  max(1, contentW+opts.Padding.Left+opts.Padding.Right),
		Height: max(1, len(lines)+opts.Padding.Top+opts.Padding.Bottom),
	}
}

// SetText updates the displayed text and marks the component dirty.
func (t *Text) SetText(text string) {
	if t.options.Text == text {
		return
	}
	t.options.Text = text
	t.MarkDirty()
}

// Text returns the current text content.
func (t *Text) Text() string { return t.options.Text }

// SetOptions replaces the TextOptions and marks dirty.
func (t *Text) SetOptions(opts TextOptions) {
	t.options = opts
	t.MarkDirty()
}

func (t *Text) stylePrefix() string {
	caps := t.theme.ColorCapabilities()
	var b strings.Builder
	if t.options.Bold {
		b.WriteString(Bold())
	}
	if t.options.Italic {
		b.WriteString(Italic())
	}
	if t.options.Underline {
		b.WriteString(Underline())
	}
	if t.options.Dim {
		b.WriteString(Dim())
	}
	if t.options.Strikethrough {
		b.WriteString(Strikethrough())
	}
	if caps > 0 {
		if t.options.Color != nil {
			b.WriteString(SetForegroundColor(*t.options.Color))
		}
		if t.options.BackgroundColor != nil {
			b.WriteString(SetBackgroundColor(*t.options.BackgroundColor))
		}
	}
	return b.String()
}

func alignHorizontal(line string, width int, align TextAlign) string {
	l := VisibleLength(line)
	if l >= width {
		return Truncate(line, width, "")
	}
	gap := width - l
	switch align {
	case TextAlignRight:
		return strings.Repeat(" ", gap) + line
	case TextAlignCenter:
		left := gap / 2
		return strings.Repeat(" ", left) + line + strings.Repeat(" ", gap-left)
	default:
		return line + strings.Repeat(" ", gap)
	}
}

// Render returns an exact Size().Width × Size().Height frame.
func (t *Text) Render() string {
	defer t.MarkClean()
	w := t.size.Width
	h := t.size.Height
	if w <= 0 || h <= 0 {
		return FitFrame(nil, w, h)
	}

	p := t.options.Padding
	innerW := max(0, w-p.Left-p.Right)
	innerH := max(0, h-p.Top-p.Bottom)
	if innerW == 0 || innerH == 0 {
		return FitFrame(nil, w, h)
	}

	var wrapped []string
	if boolOr(t.options.Wrap, true) {
		wrapped = WrapText(t.options.Text, innerW)
	} else {
		wrapped = strings.Split(t.options.Text, "\n")
	}

	if len(wrapped) > innerH {
		wrapped = wrapped[:innerH]
		if t.options.Ellipsis != "" && innerH > 0 {
			wrapped[innerH-1] = Truncate(wrapped[innerH-1], innerW, t.options.Ellipsis)
		}
	}

	padTop := p.Top
	switch t.options.VerticalAlign {
	case VAlignMiddle:
		padTop += max(0, (innerH-len(wrapped))/2)
	case VAlignBottom:
		padTop += max(0, innerH-len(wrapped))
	}

	prefix := t.stylePrefix()
	suffix := ""
	if prefix != "" {
		suffix = Reset()
	}

	lines := make([]string, h)
	leftPad := strings.Repeat(" ", p.Left)
	rightPad := strings.Repeat(" ", p.Right)
	for row := 0; row < h; row++ {
		idx := row - padTop
		if idx >= 0 && idx < len(wrapped) {
			aligned := alignHorizontal(wrapped[idx], innerW, t.options.Align)
			lines[row] = leftPad + prefix + aligned + suffix + rightPad
		} else {
			lines[row] = strings.Repeat(" ", w)
		}
	}
	return FitFrame(lines, w, h)
}
