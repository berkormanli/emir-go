package widgets

import (
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// WindowState represents a Window's lifecycle/layout state.
type WindowState string

const (
	WindowNormal    WindowState = "normal"
	WindowMinimized WindowState = "minimized"
	WindowMaximized WindowState = "maximized"
	WindowClosed    WindowState = "closed"
)

// WindowOptions configures a Window container.
type WindowOptions struct {
	Title       string
	BorderStyle tui.BorderType
	Closable    *bool
	Minimizable *bool
	Maximizable *bool
	Draggable   *bool
	Resizable   *bool
	Child       tui.Component
	OnClose     func()
	OnMinimize  func()
	OnMaximize  func()
	OnRestore   func()
}

// Window is a movable, resizable, minimizable/maximizable window implementing
// tui.Container.
type Window struct {
	tui.BaseComponent
	options      WindowOptions
	state        WindowState
	child        tui.Component
	savedPos     tui.Position
	savedSize    tui.Size
	dragging     bool
	dragOffset   tui.Position
	theme        *tui.ThemeManager
}

// NewWindow creates a Window component.
func NewWindow(id string, opts ...WindowOptions) *Window {
	var cfg WindowOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderSingle
	}
	w := &Window{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 40, Height: 12}),
		options:       cfg,
		state:         WindowNormal,
		child:         cfg.Child,
		theme:         tui.DefaultThemeManager(),
	}
	w.layoutChild()
	return w
}

func (w *Window) State() WindowState     { return w.state }
func (w *Window) Title() string          { return w.options.Title }
func (w *Window) SetTitle(t string)      { w.options.Title = t; w.MarkDirty() }
func (w *Window) Child() tui.Component   { return w.child }
func (w *Window) SetChild(c tui.Component) { w.child = c; w.layoutChild(); w.MarkDirty() }

func (w *Window) SetSize(sz tui.Size) {
	w.BaseComponent.SetSize(sz)
	w.layoutChild()
}

func (w *Window) layoutChild() {
	if w.child == nil {
		return
	}
	sz := w.Size()
	w.child.SetPosition(tui.Position{X: 1, Y: 1})
	w.child.SetSize(tui.Size{Width: max(0, sz.Width-2), Height: max(0, sz.Height-2)})
}

func (w *Window) Minimize() {
	if !boolOpt(w.options.Minimizable, true) || w.state == WindowMinimized || w.state == WindowClosed {
		return
	}
	if w.state == WindowNormal {
		w.savedPos = w.Position()
		w.savedSize = w.Size()
	}
	w.state = WindowMinimized
	w.SetVisible(false)
	if w.options.OnMinimize != nil {
		w.options.OnMinimize()
	}
	w.MarkDirty()
}

func (w *Window) Maximize(bounds tui.Rect) {
	if !boolOpt(w.options.Maximizable, true) || w.state == WindowClosed {
		return
	}
	if w.state == WindowNormal {
		w.savedPos = w.Position()
		w.savedSize = w.Size()
	}
	w.state = WindowMaximized
	w.SetVisible(true)
	w.SetPosition(tui.Position{X: bounds.X, Y: bounds.Y})
	w.SetSize(tui.Size{Width: bounds.Width, Height: bounds.Height})
	if w.options.OnMaximize != nil {
		w.options.OnMaximize()
	}
	w.MarkDirty()
}

func (w *Window) Restore() {
	if w.state == WindowNormal || w.state == WindowClosed {
		return
	}
	w.state = WindowNormal
	w.SetVisible(true)
	if w.savedSize.Width > 0 && w.savedSize.Height > 0 {
		w.SetPosition(w.savedPos)
		w.SetSize(w.savedSize)
	}
	if w.options.OnRestore != nil {
		w.options.OnRestore()
	}
	w.MarkDirty()
}

func (w *Window) Close() {
	if w.state == WindowClosed {
		return
	}
	w.state = WindowClosed
	w.SetVisible(false)
	w.Blur()
	if w.options.OnClose != nil {
		w.options.OnClose()
	}
	w.MarkDirty()
}

// Children implements tui.Container.
func (w *Window) Children() []tui.Component {
	if w.child == nil || !w.Visible() {
		return nil
	}
	return []tui.Component{w.child}
}

func (w *Window) IsDirty() bool {
	if w.BaseComponent.IsDirty() {
		return true
	}
	return w.child != nil && w.child.Visible() && w.child.IsDirty()
}

func (w *Window) HandleInput(ev tui.InputEvent) bool {
	if w.state == WindowClosed || w.state == WindowMinimized {
		return false
	}
	if ev.Type == tui.EventMouse && ev.Mouse != nil && boolOpt(w.options.Draggable, true) {
		pos := w.Position()
		sz := w.Size()
		if ev.Mouse.Action == tui.MouseRelease && w.dragging {
			w.dragging = false
			return true
		}
		if ev.Mouse.Action == tui.MouseDrag && w.dragging {
			w.SetPosition(tui.Position{
				X: max(0, ev.Mouse.X-w.dragOffset.X),
				Y: max(0, ev.Mouse.Y-w.dragOffset.Y),
			})
			return true
		}
		if ev.Mouse.Action == tui.MousePress && ev.Mouse.Button == tui.MouseLeft &&
			ev.Mouse.Y == pos.Y && ev.Mouse.X >= pos.X && ev.Mouse.X < pos.X+sz.Width {
			w.dragging = true
			w.dragOffset = tui.Position{X: ev.Mouse.X - pos.X, Y: ev.Mouse.Y - pos.Y}
			return true
		}
	}
	if w.child != nil && w.child.HandleInput(ev) {
		w.MarkDirty()
		return true
	}
	return false
}

func (w *Window) Render() string {
	defer w.MarkClean()
	sz := w.Size()
	width, height := sz.Width, sz.Height
	if width <= 0 || height <= 0 || !w.Visible() {
		return tui.FitFrame(nil, width, height)
	}

	w.layoutChild()
	sb := tui.NewScreenBuffer(width, height)
	caps := w.theme.ColorCapabilities()
	colors := w.theme.CurrentTheme().Colors
	chars := w.theme.EffectiveBorderChars(w.options.BorderStyle)
	if width < 2 || height < 2 {
		return tui.FitFrame(nil, width, height)
	}

	bc := colors.Border
	if w.Focused() {
		bc = colors.Focus
	}
	bStart, bEnd := "", ""
	if caps > 0 {
		bStart = tui.SetForegroundColor(bc)
		bEnd = tui.Reset()
	}

	innerW := width - 2
	var buttons string
	if boolOpt(w.options.Minimizable, true) {
		buttons += "_"
	}
	if boolOpt(w.options.Maximizable, true) {
		buttons += "□"
	}
	if boolOpt(w.options.Closable, true) {
		buttons += "×"
	}
	if !w.theme.UnicodeEnabled() {
		buttons = strings.ReplaceAll(strings.ReplaceAll(buttons, "□", "^"), "×", "x")
	}
	if buttons != "" {
		buttons = "[" + buttons + "]"
	}

	title := ""
	if w.options.Title != "" {
		title = " " + w.options.Title + " "
	}
	availTitle := max(0, innerW-tui.VisibleLength(buttons))
	title = tui.Truncate(title, availTitle, "…")
	fill := max(0, innerW-tui.VisibleLength(title)-tui.VisibleLength(buttons))
	top := chars.TopLeft + title + strings.Repeat(chars.Horizontal, fill) + buttons + chars.TopRight
	sb.Write(0, 0, bStart+top+bEnd, nil)

	for r := 1; r < height-1; r++ {
		sb.Write(0, r, bStart+chars.Vertical+bEnd, nil)
		sb.Write(width-1, r, bStart+chars.Vertical+bEnd, nil)
	}
	bottom := chars.BottomLeft + strings.Repeat(chars.Horizontal, innerW) + chars.BottomRight
	sb.Write(0, height-1, bStart+bottom+bEnd, nil)

	if w.child != nil && w.child.Visible() {
		cp := w.child.Position()
		cs := w.child.Size()
		sb.Write(cp.X, cp.Y, w.child.Render(), &tui.Rect{X: 1, Y: 1, Width: cs.Width, Height: cs.Height})
	}
	return tui.FitFrame(sb.StyledLines(), width, height)
}
