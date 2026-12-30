package widgets

import (
	"math"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// ScrollViewOptions configures a ScrollView container.
type ScrollViewOptions struct {
	Content       string
	Lines         []string
	Child         tui.Component
	Title         string
	ShowBorder    bool
	BorderStyle   tui.BorderType
	ShowScrollbar *bool
	Wrap          bool
	Padding       int
	StickyBottom  bool
	ScrollStep    int
}

// ScrollView is a scrollable viewport for multi-line text or a child Component.
type ScrollView struct {
	tui.BaseComponent
	options        ScrollViewOptions
	contentLines   []string
	child          tui.Component
	scrollX        int
	scrollY        int
	pinnedToBottom bool
	theme          *tui.ThemeManager
}

// NewScrollView creates a ScrollView component.
func NewScrollView(id string, opts ...ScrollViewOptions) *ScrollView {
	var cfg ScrollViewOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderRounded
	}
	if cfg.ScrollStep <= 0 {
		cfg.ScrollStep = 1
	}
	if cfg.Padding < 0 {
		cfg.Padding = 0
	}
	sv := &ScrollView{
		BaseComponent:  tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 16}),
		options:        cfg,
		child:          cfg.Child,
		pinnedToBottom: cfg.StickyBottom,
		theme:          tui.DefaultThemeManager(),
	}
	if len(cfg.Lines) > 0 {
		sv.SetLines(cfg.Lines)
	} else if cfg.Content != "" {
		sv.SetContent(cfg.Content)
	}
	return sv
}

// SetContent replaces the scrollable content from a string.
func (s *ScrollView) SetContent(content string) {
	if content == "" {
		s.contentLines = nil
	} else {
		s.contentLines = strings.Split(content, "\n")
	}
	s.syncBounds()
	if s.options.StickyBottom && s.pinnedToBottom {
		s.ScrollToBottom()
	}
	s.MarkDirty()
}

// SetLines replaces the scrollable content from a slice of lines.
func (s *ScrollView) SetLines(lines []string) {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, strings.Split(l, "\n")...)
	}
	s.contentLines = out
	s.syncBounds()
	if s.options.StickyBottom && s.pinnedToBottom {
		s.ScrollToBottom()
	}
	s.MarkDirty()
}

// AppendLines appends additional lines to the viewport content.
func (s *ScrollView) AppendLines(lines ...string) {
	for _, l := range lines {
		s.contentLines = append(s.contentLines, strings.Split(l, "\n")...)
	}
	s.syncBounds()
	if s.options.StickyBottom && s.pinnedToBottom {
		s.ScrollToBottom()
	}
	s.MarkDirty()
}

// SetChild sets a child component whose rendered output is scrolled.
func (s *ScrollView) SetChild(child tui.Component) {
	s.child = child
	s.syncBounds()
	s.MarkDirty()
}

// ScrollOffset returns the current (x, y) scroll offsets.
func (s *ScrollView) ScrollOffset() tui.Position {
	return tui.Position{X: s.scrollX, Y: s.scrollY}
}

// ScrollTo moves the scroll offset to (x, y), clamped to content bounds.
func (s *ScrollView) ScrollTo(x, y int) {
	s.scrollX = x
	s.scrollY = y
	s.syncBounds()
	s.pinnedToBottom = s.scrollY >= s.maxScrollY()
	s.MarkDirty()
}

// ScrollBy shifts the scroll offset by (dx, dy).
func (s *ScrollView) ScrollBy(dx, dy int) {
	s.ScrollTo(s.scrollX+dx, s.scrollY+dy)
}

// ScrollToTop jumps to the top of the content.
func (s *ScrollView) ScrollToTop() { s.ScrollTo(s.scrollX, 0) }

// ScrollToBottom jumps to the bottom of the content.
func (s *ScrollView) ScrollToBottom() {
	s.scrollY = s.maxScrollY()
	s.pinnedToBottom = true
	s.MarkDirty()
}

func (s *ScrollView) hasBorder() bool {
	return s.options.ShowBorder && s.options.BorderStyle != tui.BorderNone
}

func (s *ScrollView) displayLines(textWidth int) []string {
	raw := s.contentLines
	if s.child != nil {
		rendered := s.child.Render()
		if rendered == "" {
			raw = nil
		} else {
			raw = strings.Split(rendered, "\n")
		}
	}
	if !s.options.Wrap || textWidth <= 0 {
		return raw
	}
	var out []string
	for _, l := range raw {
		out = append(out, tui.WrapText(l, textWidth)...)
	}
	return out
}

func (s *ScrollView) viewportDims() (innerW, innerH, barW int) {
	sz := s.Size()
	innerW, innerH = sz.Width, sz.Height
	if s.hasBorder() {
		innerW -= 2
		innerH -= 2
	}
	innerW = max(0, innerW-s.options.Padding*2)
	innerH = max(0, innerH)
	if boolOpt(s.options.ShowScrollbar, true) && innerW > 1 {
		barW = 1
		innerW--
	}
	return innerW, innerH, barW
}

func (s *ScrollView) maxScrollY() int {
	textW, vh, _ := s.viewportDims()
	lines := s.displayLines(textW)
	return max(0, len(lines)-vh)
}

func (s *ScrollView) maxScrollX() int {
	if s.options.Wrap {
		return 0
	}
	textW, _, _ := s.viewportDims()
	maxW := 0
	for _, l := range s.displayLines(textW) {
		if lw := tui.VisibleLength(l); lw > maxW {
			maxW = lw
		}
	}
	return max(0, maxW-textW)
}

func (s *ScrollView) syncBounds() {
	if s.scrollY < 0 {
		s.scrollY = 0
	}
	if my := s.maxScrollY(); s.scrollY > my {
		s.scrollY = my
	}
	if s.scrollX < 0 {
		s.scrollX = 0
	}
	if mx := s.maxScrollX(); s.scrollX > mx {
		s.scrollX = mx
	}
}

// HandleInput handles keyboard and mouse-wheel scrolling.
func (s *ScrollView) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MouseScroll {
		if ev.Mouse.Button == tui.MouseWheelUp {
			s.ScrollBy(0, -s.options.ScrollStep)
			return true
		}
		if ev.Mouse.Button == tui.MouseWheelDown {
			s.ScrollBy(0, s.options.ScrollStep)
			return true
		}
		return false
	}
	if ev.Type != tui.EventKey {
		return false
	}
	_, vh, _ := s.viewportDims()
	switch ev.Key {
	case "up", "k":
		s.ScrollBy(0, -s.options.ScrollStep)
		return true
	case "down", "j":
		s.ScrollBy(0, s.options.ScrollStep)
		return true
	case "left", "h":
		if !s.options.Wrap {
			s.ScrollBy(-s.options.ScrollStep, 0)
			return true
		}
	case "right", "l":
		if !s.options.Wrap {
			s.ScrollBy(s.options.ScrollStep, 0)
			return true
		}
	case "pageup":
		s.ScrollBy(0, -max(1, vh))
		return true
	case "pagedown":
		s.ScrollBy(0, max(1, vh))
		return true
	case "home":
		s.ScrollToTop()
		return true
	case "end":
		s.ScrollToBottom()
		return true
	}
	return false
}

// Render returns an exact Size().Width × Size().Height frame.
func (s *ScrollView) Render() string {
	defer s.MarkClean()
	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	s.syncBounds()
	textW, vh, barW := s.viewportDims()
	allLines := s.displayLines(textW)
	caps := s.theme.ColorCapabilities()
	colors := s.theme.CurrentTheme().Colors
	unicode := s.theme.UnicodeEnabled()
	border := s.hasBorder() && w >= 2 && h >= 2
	pad := strings.Repeat(" ", s.options.Padding)

	// Scrollbar thumb calculation.
	showBar := barW > 0
	thumbStart, thumbSize := 0, vh
	if showBar && len(allLines) > vh && vh > 0 {
		thumbSize = max(1, int(math.Round(float64(vh*vh)/float64(len(allLines)))))
		maxSY := max(1, len(allLines)-vh)
		thumbStart = int(math.Round(float64(s.scrollY) / float64(maxSY) * float64(vh-thumbSize)))
	}
	thumbChar := "█"
	trackChar := "░"
	if !unicode {
		thumbChar = "#"
		trackChar = "|"
	}

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	innerW := w
	if border {
		innerW = w - 2
		chars = s.theme.EffectiveBorderChars(s.options.BorderStyle)
		if caps > 0 {
			col := colors.Border
			if s.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if s.options.Title != "" && innerW >= 2 {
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

	for r := 0; r < vh; r++ {
		idx := s.scrollY + r
		content := ""
		if idx < len(allLines) {
			if s.options.Wrap {
				content = tui.Fit(allLines[idx], textW)
			} else {
				content = tui.Fit(tui.SliceVisible(allLines[idx], s.scrollX, textW), textW)
			}
		} else {
			content = strings.Repeat(" ", textW)
		}
		row := pad + content + pad
		if showBar {
			bar := trackChar
			if len(allLines) > vh && r >= thumbStart && r < thumbStart+thumbSize {
				bar = thumbChar
			} else if len(allLines) <= vh {
				bar = " "
			}
			if caps > 0 && bar != " " {
				bar = tui.SetForegroundColor(colors.Muted) + bar + tui.Reset()
			}
			row += bar
		}
		if border {
			lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(row, innerW)+bStart+chars.Vertical+bEnd)
		} else {
			lines = append(lines, tui.Fit(row, innerW))
		}
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}
	return tui.FitFrame(lines, w, h)
}
