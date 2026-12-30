package tui

import (
	"strings"
)

// BoxOptions configures a Box container.
type BoxOptions struct {
	Padding         Insets
	Margin          Insets
	Border          bool
	BorderStyle     BorderType
	Title           string
	TitleAlign      string // "start", "center", "end"
	HorizontalAlign Alignment
	VerticalAlign   Alignment
	// BackgroundColor sets a 16-color background (-1 or nil for none).
	BackgroundColor *int
	// Content is optional plain text rendered inside the box.
	Content string
	// Wrap controls word-wrapping of Content (defaults to true when nil).
	Wrap *bool
}

// Box is a container component supporting margin, border, title, padding,
// text content, and child components.
type Box struct {
	BaseComponent
	options     BoxOptions
	children    []Component
	contentSize Size
	theme       *ThemeManager
	layoutFn    func()
}

// NewBox creates a Box with the given options.
func NewBox(id string, opts ...BoxOptions) *Box {
	var cfg BoxOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = BorderSingle
	}
	b := &Box{
		BaseComponent: NewBaseComponent(id, Position{}, Size{Width: 10, Height: 3}),
		options:       cfg,
		theme:         DefaultThemeManager(),
	}
	b.layoutFn = b.defaultLayout
	b.onResize = func(Size) {
		b.contentSize = b.computeContentArea()
		if b.layoutFn != nil {
			b.layoutFn()
		}
	}
	b.contentSize = b.computeContentArea()
	return b
}

// AddChild appends a child component and re-runs layout.
func (b *Box) AddChild(child Component) {
	b.children = append(b.children, child)
	b.runLayout()
	b.MarkDirty()
}

// RemoveChild removes a child component by ID.
func (b *Box) RemoveChild(id string) bool {
	for i, c := range b.children {
		if c.ID() == id {
			b.children = append(b.children[:i], b.children[i+1:]...)
			b.runLayout()
			b.MarkDirty()
			return true
		}
	}
	return false
}

// Children returns the slice of child components.
func (b *Box) Children() []Component { return b.children }

// ClearChildren removes all children.
func (b *Box) ClearChildren() {
	b.children = nil
	b.runLayout()
	b.MarkDirty()
}

// SetContent sets the text content displayed inside the box.
func (b *Box) SetContent(content string) {
	b.options.Content = content
	b.MarkDirty()
}

// Content returns the box's text content.
func (b *Box) Content() string { return b.options.Content }

// SetTitle updates the border title.
func (b *Box) SetTitle(title string) {
	b.options.Title = title
	b.MarkDirty()
}

// Options returns a copy of the BoxOptions.
func (b *Box) Options() BoxOptions { return b.options }

// ContentSize returns the inner drawable size after margin, border, and padding.
func (b *Box) ContentSize() Size { return b.contentSize }

// MarginOffset implements MarginProvider for FocusManager hit-testing.
func (b *Box) MarginOffset() Position {
	return Position{X: b.options.Margin.Left, Y: b.options.Margin.Top}
}

// IsDirty returns true if this box or any visible child needs re-rendering.
func (b *Box) IsDirty() bool {
	if b.BaseComponent.IsDirty() {
		return true
	}
	for _, c := range b.children {
		if c.Visible() && c.IsDirty() {
			return true
		}
	}
	return false
}

func (b *Box) hasBorder() bool {
	return b.options.Border && b.options.BorderStyle != BorderNone
}

func (b *Box) borderInset() int {
	if b.hasBorder() {
		return 1
	}
	return 0
}

func (b *Box) computeContentArea() Size {
	bi := b.borderInset()
	m := b.options.Margin
	p := b.options.Padding
	w := b.size.Width - m.Left - m.Right - bi*2 - p.Left - p.Right
	h := b.size.Height - m.Top - m.Bottom - bi*2 - p.Top - p.Bottom
	return Size{Width: max(0, w), Height: max(0, h)}
}

func (b *Box) runLayout() {
	b.contentSize = b.computeContentArea()
	if b.layoutFn != nil {
		b.layoutFn()
	}
}

func (b *Box) defaultLayout() {
	if len(b.children) == 0 {
		return
	}
	bi := b.borderInset()
	p := b.options.Padding
	cs := b.computeContentArea()
	child := b.children[0]
	childSize := child.Size()

	x := bi + p.Left
	switch b.options.HorizontalAlign {
	case AlignCenter:
		x += max(0, (cs.Width-childSize.Width)/2)
	case AlignEnd:
		x += max(0, cs.Width-childSize.Width)
	case AlignStretch:
		childSize.Width = cs.Width
	}

	y := bi + p.Top
	switch b.options.VerticalAlign {
	case AlignCenter:
		y += max(0, (cs.Height-childSize.Height)/2)
	case AlignEnd:
		y += max(0, cs.Height-childSize.Height)
	case AlignStretch:
		childSize.Height = cs.Height
	}

	if b.options.HorizontalAlign == AlignStretch || b.options.VerticalAlign == AlignStretch {
		child.SetSize(childSize)
	}
	child.SetPosition(Position{X: x, Y: y})
}

// Render draws the box border, title, content text, and visible children into
// an exact Size().Width × Size().Height frame.
func (b *Box) Render() string {
	defer b.MarkClean()
	w := b.size.Width
	h := b.size.Height
	if w <= 0 || h <= 0 {
		return FitFrame(nil, w, h)
	}

	sb := NewScreenBuffer(w, h)
	m := b.options.Margin
	p := b.options.Padding
	bi := b.borderInset()

	frameX := m.Left
	frameY := m.Top
	frameW := max(0, w-m.Left-m.Right)
	frameH := max(0, h-m.Top-m.Bottom)

	if frameW <= 0 || frameH <= 0 {
		return FitFrame(sb.StyledLines(), w, h)
	}

	caps := b.theme.ColorCapabilities()
	colors := b.theme.CurrentTheme().Colors

	// Optional background fill.
	if b.options.BackgroundColor != nil && caps > 0 {
		bgStyle := SetBackgroundColor(*b.options.BackgroundColor)
		sb.Fill(frameX+bi, frameY+bi, max(0, frameW-bi*2), max(0, frameH-bi*2), " ", bgStyle)
	}

	// Border & title.
	if b.hasBorder() && frameW >= 2 && frameH >= 2 {
		chars := b.theme.EffectiveBorderChars(b.options.BorderStyle)
		borderStyle := ""
		if caps > 0 {
			borderColor := colors.Border
			if b.Focused() {
				borderColor = colors.Focus
			}
			borderStyle = SetForegroundColor(borderColor)
		}
		reset := ""
		if borderStyle != "" {
			reset = Reset()
		}

		// Top border with optional title.
		innerW := frameW - 2
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if b.options.Title != "" && innerW >= 2 {
			title := Truncate(" "+b.options.Title+" ", innerW, "")
			tw := VisibleLength(title)
			padLeft := 0
			switch b.options.TitleAlign {
			case "center":
				padLeft = max(0, (innerW-tw)/2)
			case "end":
				padLeft = max(0, innerW-tw)
			default:
				if innerW > tw {
					padLeft = 1
				}
			}
			padRight := max(0, innerW-padLeft-tw)
			top = chars.TopLeft +
				strings.Repeat(chars.Horizontal, padLeft) +
				title +
				strings.Repeat(chars.Horizontal, padRight) +
				chars.TopRight
		}
		sb.Write(frameX, frameY, borderStyle+top+reset, nil)

		// Side borders.
		for row := 1; row < frameH-1; row++ {
			sb.Write(frameX, frameY+row, borderStyle+chars.Vertical+reset, nil)
			sb.Write(frameX+frameW-1, frameY+row, borderStyle+chars.Vertical+reset, nil)
		}

		// Bottom border.
		bottom := chars.BottomLeft + strings.Repeat(chars.Horizontal, innerW) + chars.BottomRight
		sb.Write(frameX, frameY+frameH-1, borderStyle+bottom+reset, nil)
	}

	// Content area clip rect.
	contentX := frameX + bi + p.Left
	contentY := frameY + bi + p.Top
	cs := b.computeContentArea()
	clip := &Rect{X: contentX, Y: contentY, Width: cs.Width, Height: cs.Height}

	// Text content.
	if b.options.Content != "" && cs.Width > 0 && cs.Height > 0 {
		var lines []string
		if boolOr(b.options.Wrap, true) {
			lines = WrapText(b.options.Content, cs.Width)
		} else {
			lines = strings.Split(b.options.Content, "\n")
		}
		for i, line := range lines {
			if i >= cs.Height {
				break
			}
			sb.Write(contentX, contentY+i, line, clip)
		}
	}

	// Child components (positions are relative to frame origin).
	frameClip := &Rect{
		X:      frameX + bi,
		Y:      frameY + bi,
		Width:  max(0, frameW-bi*2),
		Height: max(0, frameH-bi*2),
	}
	for _, child := range b.children {
		if !child.Visible() {
			continue
		}
		cp := child.Position()
		sb.Write(frameX+cp.X, frameY+cp.Y, child.Render(), frameClip)
	}

	return FitFrame(sb.StyledLines(), w, h)
}
