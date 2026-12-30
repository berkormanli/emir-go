package tui

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// SpinnerStyle selects the animation frame sequence.
type SpinnerStyle string

const (
	SpinnerDots   SpinnerStyle = "dots"
	SpinnerLine   SpinnerStyle = "line"
	SpinnerArc    SpinnerStyle = "arc"
	SpinnerBounce SpinnerStyle = "bounce"
	SpinnerArrow  SpinnerStyle = "arrow"
	SpinnerBox    SpinnerStyle = "box"
)

// SpinnerStatus represents the spinner's lifecycle state.
type SpinnerStatus string

const (
	SpinnerIdle     SpinnerStatus = "idle"
	SpinnerSpinning SpinnerStatus = "spinning"
	SpinnerSuccess  SpinnerStatus = "success"
	SpinnerError    SpinnerStatus = "error"
	SpinnerWarning  SpinnerStatus = "warning"
)

// SpinnerFrames maps built-in styles to their animation frames.
var SpinnerFrames = map[SpinnerStyle][]string{
	SpinnerDots:   {"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	SpinnerLine:   {"-", "\\", "|", "/"},
	SpinnerArc:    {"◜", "◠", "◝", "◞", "◡", "◟"},
	SpinnerBounce: {"⠁", "⠂", "⠄", "⡀", "⢀", "⠠", "⠐", "⠈"},
	SpinnerArrow:  {"←", "↖", "↑", "↗", "→", "↘", "↓", "↙"},
	SpinnerBox:    {"◰", "◳", "◲", "◱"},
}

// SpinnerOptions configures a Spinner component.
type SpinnerOptions struct {
	Label       string
	Style       SpinnerStyle
	Frames      []string
	Interval    time.Duration
	Color       *int
	ShowElapsed bool
	AutoStart   bool
	OnTick      func()
}

// FormatElapsed formats a duration cleanly (e.g. "420ms", "3.2s", "1m05s").
func FormatElapsed(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	mins := int(d / time.Minute)
	secs := int((d % time.Minute) / time.Second)
	return fmt.Sprintf("%dm%02ds", mins, secs)
}

// Spinner is a compact, race-safe animated status indicator. Call Destroy when
// discarding a running spinner to stop its background ticker goroutine.
type Spinner struct {
	BaseComponent
	mu           sync.Mutex
	label        string
	style        SpinnerStyle
	customFrames []string
	interval     time.Duration
	color        *int
	showElapsed  bool
	onTick       func()
	status       SpinnerStatus
	frameIndex   int
	startedAt    time.Time
	finishedAt   time.Time
	stopCh       chan struct{}
	theme        *ThemeManager
}

// NewSpinner creates a Spinner component.
func NewSpinner(id string, opts ...SpinnerOptions) *Spinner {
	var cfg SpinnerOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Style == "" {
		cfg.Style = SpinnerDots
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 80 * time.Millisecond
	}
	if cfg.Interval < 16*time.Millisecond {
		cfg.Interval = 16 * time.Millisecond
	}
	s := &Spinner{
		BaseComponent: NewBaseComponent(id, Position{}, Size{Width: max(20, VisibleLength(cfg.Label)+4), Height: 1}),
		label:         cfg.Label,
		style:         cfg.Style,
		customFrames:  cfg.Frames,
		interval:      cfg.Interval,
		color:         cfg.Color,
		showElapsed:   cfg.ShowElapsed,
		onTick:        cfg.OnTick,
		status:        SpinnerIdle,
		theme:         DefaultThemeManager(),
	}
	s.SetFocusable(false)
	if cfg.AutoStart {
		s.Start("")
	}
	return s
}

func (s *Spinner) framesLocked() []string {
	if len(s.customFrames) > 0 {
		return s.customFrames
	}
	if !s.theme.UnicodeEnabled() {
		return SpinnerFrames[SpinnerLine]
	}
	if f, ok := SpinnerFrames[s.style]; ok {
		return f
	}
	return SpinnerFrames[SpinnerDots]
}

// Start begins animating the spinner. If label is non-empty, it updates the label.
func (s *Spinner) Start(label string) {
	s.mu.Lock()
	if label != "" {
		s.label = label
	}
	if s.status != SpinnerSpinning {
		s.startedAt = time.Now()
		s.finishedAt = time.Time{}
	}
	s.status = SpinnerSpinning
	if s.stopCh == nil {
		stopCh := make(chan struct{})
		s.stopCh = stopCh
		interval := s.interval
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-stopCh:
					return
				case <-ticker.C:
					s.Tick()
				}
			}
		}()
	}
	s.dirty = true
	s.mu.Unlock()
}

// Stop halts animation and transitions a spinning spinner back to idle.
func (s *Spinner) Stop() {
	s.mu.Lock()
	s.stopTickerLocked()
	if s.status == SpinnerSpinning {
		s.finishedAt = time.Now()
		s.status = SpinnerIdle
	}
	s.dirty = true
	s.mu.Unlock()
}

func (s *Spinner) stopTickerLocked() {
	if s.stopCh != nil {
		close(s.stopCh)
		s.stopCh = nil
	}
}

// Tick advances the animation by one frame.
func (s *Spinner) Tick() {
	s.mu.Lock()
	frames := s.framesLocked()
	if len(frames) > 0 {
		s.frameIndex = (s.frameIndex + 1) % len(frames)
	}
	s.dirty = true
	cb := s.onTick
	s.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func (s *Spinner) finish(status SpinnerStatus, label string) {
	s.mu.Lock()
	s.stopTickerLocked()
	if label != "" {
		s.label = label
	}
	s.status = status
	s.finishedAt = time.Now()
	s.dirty = true
	s.mu.Unlock()
}

// Succeed stops the spinner in the success state.
func (s *Spinner) Succeed(label string) { s.finish(SpinnerSuccess, label) }

// Fail stops the spinner in the error state.
func (s *Spinner) Fail(label string) { s.finish(SpinnerError, label) }

// Warn stops the spinner in the warning state.
func (s *Spinner) Warn(label string) { s.finish(SpinnerWarning, label) }

// Status returns the current SpinnerStatus.
func (s *Spinner) Status() SpinnerStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// SetLabel updates the spinner label.
func (s *Spinner) SetLabel(label string) {
	s.mu.Lock()
	s.label = label
	s.dirty = true
	s.mu.Unlock()
}

// IsDirty safely reports whether the spinner needs re-rendering.
func (s *Spinner) IsDirty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dirty
}

// MarkDirty safely marks the spinner dirty.
func (s *Spinner) MarkDirty() {
	s.mu.Lock()
	s.dirty = true
	s.mu.Unlock()
}

// MarkClean safely clears the dirty flag.
func (s *Spinner) MarkClean() {
	s.mu.Lock()
	s.dirty = false
	s.mu.Unlock()
}

// Destroy stops the spinner's goroutine and releases resources.
func (s *Spinner) Destroy() {
	s.Stop()
	s.BaseComponent.Destroy()
}

// Render returns an exact Size().Width × Size().Height frame.
func (s *Spinner) Render() string {
	s.mu.Lock()
	status := s.status
	label := s.label
	frames := s.framesLocked()
	frame := frames[s.frameIndex%len(frames)]
	colorPtr := s.color
	showElapsed := s.showElapsed
	startedAt := s.startedAt
	finishedAt := s.finishedAt
	w := s.size.Width
	h := s.size.Height
	s.dirty = false
	s.mu.Unlock()

	caps := s.theme.ColorCapabilities()
	colors := s.theme.CurrentTheme().Colors
	unicode := s.theme.UnicodeEnabled()

	glyph := frame
	fg := colors.Primary
	if colorPtr != nil {
		fg = *colorPtr
	}
	switch status {
	case SpinnerSuccess:
		if unicode {
			glyph = "✔"
		} else {
			glyph = "+"
		}
		fg = colors.Success
	case SpinnerError:
		if unicode {
			glyph = "✖"
		} else {
			glyph = "x"
		}
		fg = colors.Error
	case SpinnerWarning:
		if unicode {
			glyph = "⚠"
		} else {
			glyph = "!"
		}
		fg = colors.Warning
	case SpinnerIdle:
		if unicode {
			glyph = "○"
		} else {
			glyph = "-"
		}
		fg = colors.TextSecondary
	}

	if caps > 0 {
		glyph = SetForegroundColor(fg) + glyph + Reset()
	}

	var parts []string
	parts = append(parts, glyph)
	if label != "" {
		parts = append(parts, label)
	}
	if showElapsed && !startedAt.IsZero() {
		end := finishedAt
		if end.IsZero() {
			end = time.Now()
		}
		elapsed := "(" + FormatElapsed(end.Sub(startedAt)) + ")"
		if caps > 0 {
			elapsed = Dim() + elapsed + Reset()
		}
		parts = append(parts, elapsed)
	}

	line := strings.Join(parts, " ")
	return FitFrame([]string{line}, w, h)
}
