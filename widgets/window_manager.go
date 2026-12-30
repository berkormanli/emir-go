package widgets

import (
	"math"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// WindowManagerOptions configures a WindowManager.
type WindowManagerOptions struct {
	TaskbarHeight int // 0 hides taskbar (default 1)
	CascadeStep   tui.Position
}

// WindowManager stacks, focuses, tiles, cascades, and draws multiple Windows.
type WindowManager struct {
	tui.BaseComponent
	windows       []*Window
	focusedID     string
	taskbarHeight int
	cascadeStep   tui.Position
	cascadeCount  int
	theme         *tui.ThemeManager
}

// NewWindowManager creates a WindowManager.
func NewWindowManager(id string, opts ...WindowManagerOptions) *WindowManager {
	var cfg WindowManagerOptions
	taskbarH := 1
	step := tui.Position{X: 2, Y: 1}
	if len(opts) > 0 {
		cfg = opts[0]
		if cfg.TaskbarHeight >= 0 {
			taskbarH = cfg.TaskbarHeight
		}
		if cfg.CascadeStep.X > 0 || cfg.CascadeStep.Y > 0 {
			step = cfg.CascadeStep
		}
	}
	return &WindowManager{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 80, Height: 24}),
		taskbarHeight: taskbarH,
		cascadeStep:   step,
		theme:         tui.DefaultThemeManager(),
	}
}

func (wm *WindowManager) AddWindow(win *Window) {
	if win == nil {
		return
	}
	if win.Position() == (tui.Position{}) {
		win.SetPosition(tui.Position{
			X: wm.cascadeCount * wm.cascadeStep.X,
			Y: wm.cascadeCount * wm.cascadeStep.Y,
		})
		wm.cascadeCount++
	}
	wm.windows = append(wm.windows, win)
	wm.FocusWindow(win.ID())
	wm.MarkDirty()
}

func (wm *WindowManager) RemoveWindow(id string) bool {
	for i, w := range wm.windows {
		if w.ID() == id {
			wm.windows = append(wm.windows[:i], wm.windows[i+1:]...)
			if wm.focusedID == id {
				wm.focusedID = ""
				if len(wm.windows) > 0 {
					wm.FocusWindow(wm.windows[len(wm.windows)-1].ID())
				}
			}
			wm.MarkDirty()
			return true
		}
	}
	return false
}

func (wm *WindowManager) Windows() []*Window { return slices.Clone(wm.windows) }

func (wm *WindowManager) FocusedWindow() *Window {
	for _, w := range wm.windows {
		if w.ID() == wm.focusedID {
			return w
		}
	}
	return nil
}

func (wm *WindowManager) FocusWindow(id string) bool {
	targetIdx := -1
	for i, w := range wm.windows {
		if w.ID() == id {
			targetIdx = i
			break
		}
	}
	if targetIdx == -1 {
		return false
	}
	target := wm.windows[targetIdx]
	wm.windows = append(wm.windows[:targetIdx], wm.windows[targetIdx+1:]...)
	wm.windows = append(wm.windows, target)
	for _, w := range wm.windows {
		if w == target {
			if w.State() == WindowMinimized {
				w.Restore()
			}
			w.Focus()
		} else {
			w.Blur()
		}
	}
	wm.focusedID = target.ID()
	wm.MarkDirty()
	return true
}

func (wm *WindowManager) CycleWindows() {
	if len(wm.windows) <= 1 {
		return
	}
	// Move bottom window to top and focus it.
	wm.FocusWindow(wm.windows[0].ID())
}

func (wm *WindowManager) CloseFocused() {
	if w := wm.FocusedWindow(); w != nil {
		w.Close()
		wm.RemoveWindow(w.ID())
	}
}

func (wm *WindowManager) workspaceHeight() int {
	return max(1, wm.Size().Height-wm.taskbarHeight)
}

func (wm *WindowManager) TileVertical() {
	n := len(wm.windows)
	if n == 0 {
		return
	}
	w, h := wm.Size().Width, wm.workspaceHeight()
	colW := max(2, w/n)
	for i, win := range wm.windows {
		win.Restore()
		cw := colW
		if i == n-1 {
			cw = w - colW*(n-1)
		}
		win.SetPosition(tui.Position{X: i * colW, Y: 0})
		win.SetSize(tui.Size{Width: cw, Height: h})
	}
	wm.MarkDirty()
}

func (wm *WindowManager) TileHorizontal() {
	n := len(wm.windows)
	if n == 0 {
		return
	}
	w, h := wm.Size().Width, wm.workspaceHeight()
	rowH := max(2, h/n)
	for i, win := range wm.windows {
		win.Restore()
		ch := rowH
		if i == n-1 {
			ch = h - rowH*(n-1)
		}
		win.SetPosition(tui.Position{X: 0, Y: i * rowH})
		win.SetSize(tui.Size{Width: w, Height: ch})
	}
	wm.MarkDirty()
}

func (wm *WindowManager) TileGrid() {
	n := len(wm.windows)
	if n == 0 {
		return
	}
	cols := int(math.Ceil(math.Sqrt(float64(n))))
	rows := int(math.Ceil(float64(n) / float64(cols)))
	w, h := wm.Size().Width, wm.workspaceHeight()
	cellW := max(2, w/cols)
	cellH := max(2, h/rows)
	for i, win := range wm.windows {
		win.Restore()
		c := i % cols
		r := i / cols
		win.SetPosition(tui.Position{X: c * cellW, Y: r * cellH})
		win.SetSize(tui.Size{Width: cellW, Height: cellH})
	}
	wm.MarkDirty()
}

func (wm *WindowManager) Cascade() {
	sz := tui.Size{Width: max(20, wm.Size().Width/2), Height: max(8, wm.workspaceHeight()/2)}
	for i, win := range wm.windows {
		win.Restore()
		win.SetPosition(tui.Position{X: i * wm.cascadeStep.X, Y: i * wm.cascadeStep.Y})
		win.SetSize(sz)
	}
	wm.MarkDirty()
}

func (wm *WindowManager) Children() []tui.Component {
	out := make([]tui.Component, 0, len(wm.windows))
	for _, w := range wm.windows {
		if w.Visible() {
			out = append(out, w)
		}
	}
	return out
}

func (wm *WindowManager) IsDirty() bool {
	if wm.BaseComponent.IsDirty() {
		return true
	}
	for _, w := range wm.windows {
		if w.Visible() && w.IsDirty() {
			return true
		}
	}
	return false
}

func (wm *WindowManager) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventKey && ev.Alt && !ev.Ctrl {
		if ev.Key == "tab" {
			wm.CycleWindows()
			return true
		}
		if ev.Key == "f4" {
			wm.CloseFocused()
			return true
		}
	}
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MousePress {
		for i := len(wm.windows) - 1; i >= 0; i-- {
			w := wm.windows[i]
			if !w.Visible() {
				continue
			}
			p, s := w.Position(), w.Size()
			if ev.Mouse.X >= p.X && ev.Mouse.X < p.X+s.Width && ev.Mouse.Y >= p.Y && ev.Mouse.Y < p.Y+s.Height {
				wm.FocusWindow(w.ID())
				return w.HandleInput(ev)
			}
		}
	}
	if fw := wm.FocusedWindow(); fw != nil && fw.Visible() {
		if fw.HandleInput(ev) {
			wm.MarkDirty()
			return true
		}
	}
	return false
}

func (wm *WindowManager) Render() string {
	defer wm.MarkClean()
	sz := wm.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	sb := tui.NewScreenBuffer(w, h)
	wsH := wm.workspaceHeight()
	clip := &tui.Rect{X: 0, Y: 0, Width: w, Height: wsH}
	for _, win := range wm.windows {
		if !win.Visible() {
			continue
		}
		p := win.Position()
		sb.Write(p.X, p.Y, win.Render(), clip)
	}

	if wm.taskbarHeight > 0 && h >= 1 {
		caps := wm.theme.ColorCapabilities()
		colors := wm.theme.CurrentTheme().Colors
		var parts []string
		for _, win := range wm.windows {
			lbl := " " + win.Title() + " "
			if win.ID() == wm.focusedID {
				lbl = "[" + win.Title() + "]"
			}
			parts = append(parts, lbl)
		}
		bar := tui.Fit(strings.Join(parts, " "), w)
		if caps > 0 {
			bar = tui.SetBackgroundColor(colors.Border) + tui.SetForegroundColor(colors.TextPrimary) + bar + tui.Reset()
		}
		sb.Write(0, h-1, bar, nil)
	}
	return tui.FitFrame(sb.StyledLines(), w, h)
}
