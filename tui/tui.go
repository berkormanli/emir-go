package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

// RenderMode selects how TUI frames are written to the terminal.
type RenderMode string

const (
	// RenderFull clears and redraws every component each frame.
	RenderFull RenderMode = "full"
	// RenderDiff uses ScreenBuffer to emit only changed cells.
	RenderDiff RenderMode = "diff"
)

// Options configures a TUI application.
type Options struct {
	RenderMode      RenderMode
	Mouse           bool
	BracketedPaste  *bool
	ExitOnCtrlC     *bool
	ExitOnEscape    *bool
	AlternateScreen *bool
	AutoFocus       *bool
	SuspendOnCtrlZ  *bool
	RefreshInterval time.Duration
	Theme           *Theme
	ThemeName       string
}

// RootOptions configures placement of the root component.
type RootOptions struct {
	// Fill stretches the root component to fill the terminal. When nil,
	// Containers fill automatically and other components do not.
	Fill *bool
	// Center centers non-filling root components on screen (default true).
	Center *bool
}

// BoolPtr returns a pointer to v (convenience helper for Options / RootOptions).
func BoolPtr(v bool) *bool { return &v }

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

// TUI hosts components, manages the terminal lifecycle, routes input, and
// renders frames on a single serialized event-loop goroutine.
type TUI struct {
	Name        string
	Version     string
	Description string
	Terminal    *TerminalController

	mu              sync.Mutex
	components      []Component
	root            Component
	rootOptions     RootOptions
	options         Options
	focusManager    *FocusManager
	screenBuffer    *ScreenBuffer
	keyHandlers     map[string][]InputListener
	stopCallbacks   []func()
	resizeCallbacks []func(Size)
	renderCh        chan struct{}
	stopCh          chan struct{}
	stopOnce        sync.Once
	running         bool
	lastFrameBytes  int
}

// New creates a new TUI application.
func New(name, version, description string, opts ...Options) *TUI {
	var cfg Options
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.RenderMode == "" {
		cfg.RenderMode = RenderFull
	}
	return &TUI{
		Name:         name,
		Version:      version,
		Description:  description,
		Terminal:     NewTerminalController(),
		options:      cfg,
		focusManager: NewFocusManager(),
		keyHandlers:  make(map[string][]InputListener),
		renderCh:     make(chan struct{}, 1),
	}
}

// AddComponent appends a component (later components draw on top).
func (t *TUI) AddComponent(c Component) {
	t.components = append(t.components, c)
	t.focusManager.SetComponents(t.components)
	if t.isRunning() && boolOr(t.options.AutoFocus, true) {
		t.focusManager.FocusFirst()
	}
	t.RequestRender()
}

// RemoveComponent removes the component with the given ID.
func (t *TUI) RemoveComponent(id string) bool {
	for i, c := range t.components {
		if c.ID() == id {
			t.components = append(t.components[:i], t.components[i+1:]...)
			if c == t.root {
				t.root = nil
			}
			t.focusManager.SetComponents(t.components)
			if t.isRunning() && boolOr(t.options.AutoFocus, true) {
				t.focusManager.FocusFirst()
			}
			t.RequestRender()
			return true
		}
	}
	return false
}

// GetComponent returns the top-level component matching id, or nil.
func (t *TUI) GetComponent(id string) Component {
	for _, c := range t.components {
		if c.ID() == id {
			return c
		}
	}
	return nil
}

// SetRootComponent replaces all components with root and focuses its first
// focusable element.
func (t *TUI) SetRootComponent(root Component, opts ...RootOptions) {
	for _, existing := range t.components {
		if existing != root {
			existing.Blur()
		}
	}
	t.components = []Component{root}
	t.root = root
	if len(opts) > 0 {
		t.rootOptions = opts[0]
	} else {
		t.rootOptions = RootOptions{}
	}
	t.focusManager.SetComponents(t.components)
	t.layoutRoot()
	if list := t.focusManager.FocusableComponents(); len(list) > 0 {
		t.focusManager.Focus(list[0])
	} else {
		t.focusManager.Focus(root)
	}
	t.RequestRender()
}

// RootComponent returns the component set via SetRootComponent, if any.
func (t *TUI) RootComponent() Component { return t.root }

// Focus moves focus to the component with id.
func (t *TUI) Focus(id string) bool {
	ok := t.focusManager.FocusByID(id)
	t.RequestRender()
	return ok
}

// FocusNext moves focus to the next focusable component.
func (t *TUI) FocusNext() {
	t.focusManager.FocusNext()
	t.RequestRender()
}

// FocusPrevious moves focus to the previous focusable component.
func (t *TUI) FocusPrevious() {
	t.focusManager.FocusPrevious()
	t.RequestRender()
}

// FocusedComponent returns the currently focused component.
func (t *TUI) FocusedComponent() Component { return t.focusManager.Focused() }

// FocusManager returns the underlying FocusManager.
func (t *TUI) FocusManager() *FocusManager { return t.focusManager }

// OnKey binds a global shortcut evaluated before the focused component.
// Return false from handler to allow the key to propagate to components.
func (t *TUI) OnKey(combo string, handler InputListener) {
	key := NormalizeKeyCombo(combo)
	t.keyHandlers[key] = append(t.keyHandlers[key], handler)
}

// OffKey removes all global shortcuts registered for combo.
func (t *TUI) OffKey(combo string) {
	delete(t.keyHandlers, NormalizeKeyCombo(combo))
}

// OnResize registers a callback invoked when the terminal size changes.
func (t *TUI) OnResize(cb func(Size)) {
	t.resizeCallbacks = append(t.resizeCallbacks, cb)
}

// OnStop registers a callback invoked after the TUI stops and restores the terminal.
func (t *TUI) OnStop(cb func()) {
	t.stopCallbacks = append(t.stopCallbacks, cb)
}

// LastFrameBytes returns the byte count written by the most recent frame.
func (t *TUI) LastFrameBytes() int { return t.lastFrameBytes }

// RequestRender schedules a frame draw on the event loop. Safe to call from any
// goroutine.
func (t *TUI) RequestRender() {
	select {
	case t.renderCh <- struct{}{}:
	default:
	}
}

// Stop signals the running TUI loop to exit cleanly. Safe to call multiple times
// or from any goroutine.
func (t *TUI) Stop() {
	t.mu.Lock()
	ch := t.stopCh
	t.mu.Unlock()
	if ch != nil {
		t.stopOnce.Do(func() {
			close(ch)
		})
	}
}

// IsRunning reports whether the TUI event loop is currently active.
func (t *TUI) IsRunning() bool {
	return t.isRunning()
}

func (t *TUI) isRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.running
}

func (t *TUI) layoutRoot() {
	if t.root == nil {
		return
	}
	size := t.Terminal.TerminalSize()
	if aware, ok := t.root.(ScreenSizeAware); ok {
		aware.UpdateScreenSize(size)
		return
	}
	_, isContainer := t.root.(Container)
	fill := boolOr(t.rootOptions.Fill, isContainer)
	if fill {
		t.root.SetSize(size)
		t.root.SetPosition(Position{X: 0, Y: 0})
		return
	}
	if boolOr(t.rootOptions.Center, true) {
		rs := t.root.Size()
		t.root.SetPosition(Position{
			X: max(0, (size.Width-rs.Width)/2),
			Y: max(0, (size.Height-rs.Height)/2),
		})
	}
}

// RenderFrame renders all visible components into an off-screen buffer and
// returns the styled frame string without touching the terminal. Useful for
// headless unit tests.
func (t *TUI) RenderFrame() string {
	size := t.Terminal.TerminalSize()
	if t.root != nil {
		t.layoutRoot()
	}
	sb := NewScreenBuffer(size.Width, size.Height)
	for _, c := range t.components {
		if !c.Visible() {
			continue
		}
		origin := renderOriginOf(c)
		sb.Write(origin.X, origin.Y, c.Render(), nil)
	}
	return strings.Join(sb.StyledLines(), "\n")
}

func (t *TUI) render() {
	size := t.Terminal.TerminalSize()
	if t.options.RenderMode == RenderDiff {
		if t.screenBuffer == nil {
			t.screenBuffer = NewScreenBuffer(size.Width, size.Height)
		} else if t.screenBuffer.Width() != size.Width || t.screenBuffer.Height() != size.Height {
			t.screenBuffer.Resize(size.Width, size.Height)
		}
		t.screenBuffer.Clear()
		for _, c := range t.components {
			if !c.Visible() {
				continue
			}
			origin := renderOriginOf(c)
			t.screenBuffer.Write(origin.X, origin.Y, c.Render(), nil)
		}
		diff := t.screenBuffer.Diff()
		t.lastFrameBytes = len(diff)
		if diff != "" {
			_ = t.Terminal.Write(diff)
		}
		return
	}

	var out strings.Builder
	out.WriteString(ClearScreen())
	out.WriteString(MoveCursor(1, 1))
	for _, c := range t.components {
		if !c.Visible() {
			continue
		}
		origin := renderOriginOf(c)
		lines := strings.Split(c.Render(), "\n")
		for row, line := range lines {
			y := origin.Y + row + 1
			if y < 1 || y > size.Height {
				continue
			}
			out.WriteString(MoveCursor(origin.X+1, y))
			out.WriteString(line)
			out.WriteString(Reset())
		}
	}
	frame := out.String()
	t.lastFrameBytes = len(frame)
	_ = t.Terminal.Write(frame)
}

func renderOriginOf(c Component) Position {
	if ro, ok := c.(RenderOriginProvider); ok {
		return ro.RenderOrigin()
	}
	return c.Position()
}

// Run starts the interactive TUI and blocks until Stop is called, ctx is
// cancelled, SIGINT/SIGTERM arrives, or Ctrl+C / unhandled Escape exits.
// Terminal state is always restored on return, including on panic.
func (t *TUI) Run(ctx context.Context) (retErr error) {
	if ctx == nil {
		ctx = context.Background()
	}

	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return errors.New("TUI is already running")
	}
	if !t.Terminal.IsTUISupported() {
		reason := t.Terminal.UnsupportedReason()
		t.mu.Unlock()
		if reason != "" {
			return fmt.Errorf("TUI is not supported in this terminal environment: %s", reason)
		}
		return errors.New("TUI is not supported in this terminal environment")
	}
	t.running = true
	t.stopOnce = sync.Once{}
	t.stopCh = make(chan struct{})
	stopCh := t.stopCh
	t.mu.Unlock()

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	defer func() {
		if r := recover(); r != nil {
			t.Terminal.Restore()
			retErr = fmt.Errorf("TUI panic: %v", r)
		}
		t.mu.Lock()
		t.running = false
		t.screenBuffer = nil
		t.mu.Unlock()
		t.Terminal.Restore()
		for _, cb := range t.stopCallbacks {
			func() {
				defer func() { _ = recover() }()
				cb()
			}()
		}
	}()

	if err := t.Terminal.EnableRawMode(); err != nil {
		return err
	}
	if boolOr(t.options.AlternateScreen, true) {
		t.Terminal.EnterAlternateScreen()
	}
	t.Terminal.HideCursor()
	t.Terminal.ClearScreen()

	caps := t.Terminal.DetectCapabilities()
	tm := DefaultThemeManager()
	tm.SetColorCapabilities(caps.Colors)
	tm.SetUnicodeEnabled(caps.Unicode)
	if t.options.Theme != nil {
		tm.SetTheme(*t.options.Theme)
	} else if t.options.ThemeName != "" {
		tm.SetThemeByName(t.options.ThemeName)
	}

	if t.options.Mouse {
		t.Terminal.EnableMouse(false)
	}
	if boolOr(t.options.BracketedPaste, true) {
		t.Terminal.EnableBracketedPaste()
	}

	t.layoutRoot()
	if boolOr(t.options.AutoFocus, true) {
		t.focusManager.FocusFirst()
	}

	// Signal handling.
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	resizeCh := make(chan struct{}, 1)
	watchResize(runCtx, resizeCh)

	contCh := make(chan struct{}, 1)
	watchContinue(runCtx, contCh)

	inputCh := make(chan InputEvent, 64)
	go t.readInputLoop(runCtx, inputCh)

	var ticker *time.Ticker
	var tickCh <-chan time.Time
	if t.options.RefreshInterval > 0 {
		ticker = time.NewTicker(t.options.RefreshInterval)
		defer ticker.Stop()
		tickCh = ticker.C
	}

	t.render()

	for {
		select {
		case <-runCtx.Done():
			return nil
		case <-stopCh:
			return nil
		case <-sigCh:
			return nil
		case <-resizeCh:
			size := t.Terminal.TerminalSize()
			t.layoutRoot()
			for _, cb := range t.resizeCallbacks {
				cb(size)
			}
			if t.screenBuffer != nil {
				t.screenBuffer.Resize(size.Width, size.Height)
				t.Terminal.ClearScreen()
			}
			t.render()
		case <-contCh:
			_ = t.Terminal.EnableRawMode()
			if boolOr(t.options.AlternateScreen, true) {
				t.Terminal.EnterAlternateScreen()
			}
			t.Terminal.HideCursor()
			if t.options.Mouse {
				t.Terminal.EnableMouse(false)
			}
			if boolOr(t.options.BracketedPaste, true) {
				t.Terminal.EnableBracketedPaste()
			}
			if t.screenBuffer != nil {
				t.screenBuffer.Invalidate()
			}
			t.render()
		case ev := <-inputCh:
			if t.dispatchInput(ev) {
				return nil
			}
			t.render()
		case <-t.renderCh:
			t.render()
		case <-tickCh:
			if t.anyDirty() {
				t.render()
			}
		}
	}
}

func (t *TUI) anyDirty() bool {
	for _, c := range t.components {
		if c.Visible() && c.IsDirty() {
			return true
		}
	}
	return false
}

// dispatchInput returns true if the TUI should exit.
func (t *TUI) dispatchInput(ev InputEvent) bool {
	if ev.Type == EventKey {
		if ev.Ctrl && ev.Key == "c" && !ev.Alt && boolOr(t.options.ExitOnCtrlC, true) {
			return true
		}
		if ev.Ctrl && ev.Key == "z" && !ev.Alt && boolOr(t.options.SuspendOnCtrlZ, true) && runtime.GOOS != "windows" {
			t.Terminal.Restore()
			suspendProcess()
			return false
		}

		combo := EventToKeyCombo(ev)
		if handlers := t.keyHandlers[combo]; len(handlers) > 0 {
			consumed := false
			for _, h := range handlers {
				if h(ev) {
					consumed = true
				}
			}
			if consumed {
				return false
			}
		}
	}

	handled := t.focusManager.HandleInput(ev)
	if !handled && ev.Type == EventKey && ev.Key == "escape" && !ev.Ctrl && !ev.Alt && boolOr(t.options.ExitOnEscape, true) {
		return true
	}
	return false
}

func (t *TUI) readInputLoop(ctx context.Context, out chan<- InputEvent) {
	in := t.Terminal.in
	if in == nil {
		return
	}
	buf := make([]byte, 1024)
	var pending []byte

	for {
		n, err := in.Read(buf)
		if n > 0 {
			chunk := make([]byte, len(pending)+n)
			copy(chunk, pending)
			copy(chunk[len(pending):], buf[:n])

			res := ParseInputSequence(chunk)
			pending = res.Rest
			if len(pending) > maxPendingLen && !bytes.HasPrefix(pending, pasteStart) {
				pending = nil
			}
			if len(pending) > maxPasteBufferLen {
				pending = nil
			}

			for _, ev := range res.Events {
				select {
				case out <- ev:
				case <-ctx.Done():
					return
				}
			}
		}
		if err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		default:
		}
	}
}
