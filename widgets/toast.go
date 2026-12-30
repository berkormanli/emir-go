package widgets

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/berkormanli/emir-go/tui"
)

// ToastType classifies notification severity.
type ToastType string

const (
	ToastSuccess ToastType = "success"
	ToastError   ToastType = "error"
	ToastWarning ToastType = "warning"
	ToastInfo    ToastType = "info"
)

// ToastMessage represents a single toast notification.
type ToastMessage struct {
	ID         string
	Type       ToastType
	Title      string
	Message    string
	Duration   time.Duration
	Persistent bool
}

// ToastManager manages a bounded queue of timed toast notifications safely
// across goroutines. Call Destroy to cancel all active timers.
type ToastManager struct {
	mu              sync.Mutex
	maxToasts       int
	defaultDuration time.Duration
	toasts          []ToastMessage
	timers          map[string]*time.Timer
	onChange        func()
	counter         atomic.Uint64
}

// NewToastManager creates a ToastManager.
func NewToastManager(maxToasts int, defaultDuration time.Duration) *ToastManager {
	if maxToasts <= 0 {
		maxToasts = 5
	}
	if defaultDuration <= 0 {
		defaultDuration = 4 * time.Second
	}
	return &ToastManager{
		maxToasts:       maxToasts,
		defaultDuration: defaultDuration,
		timers:          make(map[string]*time.Timer),
	}
}

// SetOnChange registers a callback invoked whenever toasts are added or dismissed.
func (tm *ToastManager) SetOnChange(fn func()) {
	tm.mu.Lock()
	tm.onChange = fn
	tm.mu.Unlock()
}

// Show displays a toast notification and returns its ID.
func (tm *ToastManager) Show(msg ToastMessage) string {
	tm.mu.Lock()
	if msg.ID == "" {
		msg.ID = fmt.Sprintf("toast-%d", tm.counter.Add(1))
	}
	if msg.Type == "" {
		msg.Type = ToastInfo
	}
	if msg.Duration <= 0 {
		msg.Duration = tm.defaultDuration
	}
	for len(tm.toasts) >= tm.maxToasts {
		oldest := tm.toasts[0]
		tm.toasts = tm.toasts[1:]
		if t, ok := tm.timers[oldest.ID]; ok {
			t.Stop()
			delete(tm.timers, oldest.ID)
		}
	}
	tm.toasts = append(tm.toasts, msg)
	if !msg.Persistent {
		id := msg.ID
		tm.timers[id] = time.AfterFunc(msg.Duration, func() {
			tm.Dismiss(id)
		})
	}
	cb := tm.onChange
	tm.mu.Unlock()
	if cb != nil {
		cb()
	}
	return msg.ID
}

func (tm *ToastManager) Success(message string) string {
	return tm.Show(ToastMessage{Type: ToastSuccess, Message: message})
}
func (tm *ToastManager) Error(message string) string {
	return tm.Show(ToastMessage{Type: ToastError, Message: message})
}
func (tm *ToastManager) Warning(message string) string {
	return tm.Show(ToastMessage{Type: ToastWarning, Message: message})
}
func (tm *ToastManager) Info(message string) string {
	return tm.Show(ToastMessage{Type: ToastInfo, Message: message})
}

// Dismiss removes a toast by ID and cancels its timer.
func (tm *ToastManager) Dismiss(id string) bool {
	tm.mu.Lock()
	if t, ok := tm.timers[id]; ok {
		t.Stop()
		delete(tm.timers, id)
	}
	removed := false
	for i, msg := range tm.toasts {
		if msg.ID == id {
			tm.toasts = append(tm.toasts[:i], tm.toasts[i+1:]...)
			removed = true
			break
		}
	}
	cb := tm.onChange
	tm.mu.Unlock()
	if removed && cb != nil {
		cb()
	}
	return removed
}

// Clear dismisses all active toasts and cancels all timers.
func (tm *ToastManager) Clear() {
	tm.mu.Lock()
	for id, t := range tm.timers {
		t.Stop()
		delete(tm.timers, id)
	}
	tm.toasts = nil
	cb := tm.onChange
	tm.mu.Unlock()
	if cb != nil {
		cb()
	}
}

// Toasts returns a snapshot copy of active toasts.
func (tm *ToastManager) Toasts() []ToastMessage {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return slices.Clone(tm.toasts)
}

// Destroy cancels all timers and clears active toasts.
func (tm *ToastManager) Destroy() { tm.Clear() }

// ToastView renders the active notifications managed by a ToastManager.
type ToastView struct {
	tui.BaseComponent
	manager *ToastManager
	theme   *tui.ThemeManager
}

// NewToastView creates a non-focusable ToastView bound to manager.
func NewToastView(id string, manager *ToastManager) *ToastView {
	if manager == nil {
		manager = NewToastManager(5, 4*time.Second)
	}
	tv := &ToastView{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 40, Height: 6}),
		manager:       manager,
		theme:         tui.DefaultThemeManager(),
	}
	tv.SetFocusable(false)
	return tv
}

func (tv *ToastView) Manager() *ToastManager { return tv.manager }

func (tv *ToastView) Render() string {
	defer tv.MarkClean()
	sz := tv.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	toasts := tv.manager.Toasts()
	caps := tv.theme.ColorCapabilities()
	colors := tv.theme.CurrentTheme().Colors
	unicode := tv.theme.UnicodeEnabled()
	chars := tv.theme.EffectiveBorderChars(tui.BorderRounded)

	var lines []string
	innerW := max(0, w-2)
	for _, msg := range toasts {
		if len(lines) >= h {
			break
		}
		icon, col := "i", colors.Info
		if unicode {
			icon = "ℹ"
		}
		switch msg.Type {
		case ToastSuccess:
			icon, col = "+", colors.Success
			if unicode {
				icon = "✔"
			}
		case ToastWarning:
			icon, col = "!", colors.Warning
			if unicode {
				icon = "⚠"
			}
		case ToastError:
			icon, col = "x", colors.Error
			if unicode {
				icon = "✖"
			}
		}
		bStart, bEnd := "", ""
		if caps > 0 {
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		body := icon + " " + msg.Message
		if msg.Title != "" {
			body = icon + " " + msg.Title + ": " + msg.Message
		}
		if w >= 4 && h >= len(lines)+3 {
			lines = append(lines, bStart+chars.TopLeft+strings.Repeat(chars.Horizontal, innerW)+chars.TopRight+bEnd)
			lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(" "+body, innerW)+bStart+chars.Vertical+bEnd)
			lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
		} else {
			lines = append(lines, bStart+tui.Fit(body, w)+bEnd)
		}
	}

	return tui.FitFrame(lines, w, h)
}
