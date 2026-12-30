package widgets

import (
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// ModalOptions configures a Modal overlay.
type ModalOptions struct {
	Title                string
	ShowBorder           *bool
	BorderStyle          tui.BorderType
	CloseOnEscape        *bool
	CloseOnBackdropClick bool
	ShowBackdrop         *bool
	BackdropChar         string
	Padding              tui.Insets
}

// Modal is a centered overlay panel with optional dimmed backdrop, Escape
// dismissal, and child component delegation. It implements tui.ScreenSizeAware
// and tui.RenderOriginProvider so TUI renders it full-screen centered.
type Modal struct {
	tui.BaseComponent
	options    ModalOptions
	open       bool
	content    string
	child      tui.Component
	screenSize tui.Size
	onClose    func()
	theme      *tui.ThemeManager
}

// NewModal creates a Modal overlay. Call Show() to make it visible.
func NewModal(id string, opts ...ModalOptions) *Modal {
	var cfg ModalOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderRounded
	}
	if cfg.BackdropChar == "" {
		cfg.BackdropChar = "░"
	}
	m := &Modal{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 44, Height: 10}),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	m.SetVisible(false)
	return m
}

// Show opens the modal and focuses it.
func (m *Modal) Show() {
	m.open = true
	m.SetVisible(true)
	m.Focus()
	m.MarkDirty()
}

// Hide closes the modal and fires OnClose if it was open.
func (m *Modal) Hide() {
	if !m.open {
		return
	}
	m.open = false
	m.SetVisible(false)
	m.Blur()
	m.MarkDirty()
	if m.onClose != nil {
		m.onClose()
	}
}

// IsOpen reports whether the modal is currently open.
func (m *Modal) IsOpen() bool { return m.open }

// SetTitle updates the modal title.
func (m *Modal) SetTitle(title string) {
	m.options.Title = title
	m.MarkDirty()
}

// SetContent sets plain text body content for the modal.
func (m *Modal) SetContent(content string) {
	m.content = content
	m.MarkDirty()
}

// Content returns the modal body text.
func (m *Modal) Content() string { return m.content }

// SetChild attaches a child component rendered inside the modal body.
func (m *Modal) SetChild(child tui.Component) {
	m.child = child
	m.MarkDirty()
}

// Child returns the attached child component, if any.
func (m *Modal) Child() tui.Component { return m.child }

// SetOnClose registers a callback invoked when the modal closes.
func (m *Modal) SetOnClose(fn func()) { m.onClose = fn }

// UpdateScreenSize records the terminal size so the modal centers itself.
func (m *Modal) UpdateScreenSize(s tui.Size) {
	m.screenSize = s
	ps := m.Size()
	m.SetPosition(tui.Position{
		X: max(0, (s.Width-ps.Width)/2),
		Y: max(0, (s.Height-ps.Height)/2),
	})
	m.MarkDirty()
}

// RenderOrigin returns (0, 0) when rendering with a full-screen backdrop.
func (m *Modal) RenderOrigin() tui.Position {
	if m.screenSize.Width > 0 && m.screenSize.Height > 0 && boolOpt(m.options.ShowBackdrop, true) {
		return tui.Position{X: 0, Y: 0}
	}
	return m.Position()
}

// IsDirty returns true if the modal or its visible child needs redrawing.
func (m *Modal) IsDirty() bool {
	if m.BaseComponent.IsDirty() {
		return true
	}
	return m.child != nil && m.child.Visible() && m.child.IsDirty()
}

// HandleInput delegates input to the child when open, handles Escape, and
// supports backdrop click dismissal.
func (m *Modal) HandleInput(ev tui.InputEvent) bool {
	if !m.open {
		return false
	}
	if m.child != nil && m.child.HandleInput(ev) {
		m.MarkDirty()
		return true
	}
	if ev.Type == tui.EventKey && ev.Key == "escape" && !ev.Ctrl && !ev.Alt && boolOpt(m.options.CloseOnEscape, true) {
		m.Hide()
		return true
	}
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MousePress && m.options.CloseOnBackdropClick {
		pos := m.Position()
		sz := m.Size()
		inside := ev.Mouse.X >= pos.X && ev.Mouse.X < pos.X+sz.Width &&
			ev.Mouse.Y >= pos.Y && ev.Mouse.Y < pos.Y+sz.Height
		if !inside {
			m.Hide()
			return true
		}
	}
	return false
}

func (m *Modal) renderPanel(bodyLines []string) []string {
	sz := m.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return nil
	}

	caps := m.theme.ColorCapabilities()
	colors := m.theme.CurrentTheme().Colors
	border := boolOpt(m.options.ShowBorder, true) && m.options.BorderStyle != tui.BorderNone && w >= 2 && h >= 2
	bi := 0
	if border {
		bi = 1
	}
	p := m.options.Padding
	innerW := max(0, w-bi*2)
	contentW := max(0, innerW-p.Left-p.Right)
	contentH := max(0, h-bi*2-p.Top-p.Bottom)

	if len(bodyLines) == 0 && contentW > 0 && contentH > 0 {
		if m.child != nil {
			m.child.SetSize(tui.Size{Width: contentW, Height: contentH})
			bodyLines = strings.Split(m.child.Render(), "\n")
		} else if m.content != "" {
			bodyLines = tui.WrapText(m.content, contentW)
		}
	}

	lines := make([]string, 0, h)
	bStart, bEnd := "", ""
	var chars tui.BorderChars
	if border {
		chars = m.theme.EffectiveBorderChars(m.options.BorderStyle)
		if caps > 0 {
			bStart = tui.SetForegroundColor(colors.Focus)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if m.options.Title != "" && innerW >= 2 {
			t := tui.Truncate(" "+m.options.Title+" ", innerW, "")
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

	leftPad := strings.Repeat(" ", p.Left)
	rightPad := strings.Repeat(" ", p.Right)
	bodyTotal := h - bi*2
	for r := 0; r < bodyTotal; r++ {
		var inner string
		bodyIdx := r - p.Top
		if bodyIdx >= 0 && bodyIdx < contentH && bodyIdx < len(bodyLines) {
			inner = leftPad + tui.Fit(bodyLines[bodyIdx], contentW) + rightPad
		} else {
			inner = strings.Repeat(" ", innerW)
		}
		if border {
			lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(inner, innerW)+bStart+chars.Vertical+bEnd)
		} else {
			lines = append(lines, tui.Fit(inner, innerW))
		}
	}

	if border {
		bottom := chars.BottomLeft + strings.Repeat(chars.Horizontal, innerW) + chars.BottomRight
		lines = append(lines, bStart+bottom+bEnd)
	}
	return lines
}

func (m *Modal) composeOverBackdrop(panelLines []string) string {
	if m.screenSize.Width <= 0 || m.screenSize.Height <= 0 || !boolOpt(m.options.ShowBackdrop, true) {
		return tui.FitFrame(panelLines, m.Size().Width, m.Size().Height)
	}

	sb := tui.NewScreenBuffer(m.screenSize.Width, m.screenSize.Height)
	ch := m.options.BackdropChar
	if !m.theme.UnicodeEnabled() && tui.VisibleLength(ch) > 0 && ch[0] >= 0x80 {
		ch = "."
	}
	style := tui.Dim()
	if m.theme.ColorCapabilities() > 0 {
		style += tui.SetForegroundColor(m.theme.CurrentTheme().Colors.Muted)
	}
	sb.Fill(0, 0, m.screenSize.Width, m.screenSize.Height, ch, style)
	pos := m.Position()
	sb.Write(pos.X, pos.Y, strings.Join(panelLines, "\n"), nil)
	return tui.FitFrame(sb.StyledLines(), m.screenSize.Width, m.screenSize.Height)
}

// Render returns either the centered panel over a backdrop (when UpdateScreenSize
// has been called) or the panel frame of exact Size().Width × Size().Height.
func (m *Modal) Render() string {
	defer m.MarkClean()
	return m.composeOverBackdrop(m.renderPanel(nil))
}
