package tui

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// ProgressBarStyle selects the visual style of a ProgressBar.
type ProgressBarStyle string

const (
	ProgressStyleBar     ProgressBarStyle = "bar"
	ProgressStyleBlocks  ProgressBarStyle = "blocks"
	ProgressStyleLine    ProgressBarStyle = "line"
	ProgressStyleDots    ProgressBarStyle = "dots"
	ProgressStyleSpinner ProgressBarStyle = "spinner"
)

type progressGlyphs struct {
	fill, empty, start, end string
}

var progressStyleGlyphs = map[ProgressBarStyle]progressGlyphs{
	ProgressStyleBar:    {fill: "█", empty: "░", start: "[", end: "]"},
	ProgressStyleBlocks: {fill: "■", empty: "□"},
	ProgressStyleLine:   {fill: "━", empty: "─", start: "┣", end: "┫"},
	ProgressStyleDots:   {fill: "●", empty: "○"},
}

var progressASCIIGlyphs = progressGlyphs{fill: "#", empty: "-", start: "[", end: "]"}

// ProgressBarOptions configures a ProgressBar component.
type ProgressBarOptions struct {
	Label          string
	ShowLabel      *bool
	ShowPercentage *bool
	ShowValue      bool
	Style          ProgressBarStyle
	Indeterminate  bool
	Total          float64
	FillChar       string
	EmptyChar      string
	BarStart       string
	BarEnd         string
	Width          int
	Color          *int
	EmptyColor     *int
	AnimationSpeed time.Duration
	OnTick         func()
}

// ProgressBar renders determinate and indeterminate progress indicators.
// Call Destroy when discarding an indeterminate ProgressBar to stop its timer.
type ProgressBar struct {
	BaseComponent
	mu       sync.Mutex
	progress float64
	total    float64
	options  ProgressBarOptions
	frame    int
	stopCh   chan struct{}
	theme    *ThemeManager
}

// NewProgressBar creates a ProgressBar component.
func NewProgressBar(id string, opts ...ProgressBarOptions) *ProgressBar {
	var cfg ProgressBarOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Style == "" {
		cfg.Style = ProgressStyleBar
	}
	if cfg.Total <= 0 {
		cfg.Total = 100
	}
	if cfg.Width <= 0 {
		cfg.Width = 40
	}
	if cfg.AnimationSpeed <= 0 {
		cfg.AnimationSpeed = 100 * time.Millisecond
	}
	h := 1
	if cfg.Label != "" && boolOr(cfg.ShowLabel, true) && cfg.Style != ProgressStyleSpinner {
		h = 2
	}
	pb := &ProgressBar{
		BaseComponent: NewBaseComponent(id, Position{}, Size{Width: cfg.Width, Height: h}),
		total:         cfg.Total,
		options:       cfg,
		theme:         DefaultThemeManager(),
	}
	pb.SetFocusable(false)
	if cfg.Indeterminate {
		pb.Start()
	}
	return pb
}

// SetProgress sets the current progress value (clamped to [0, Total]).
func (p *ProgressBar) SetProgress(v float64) {
	p.mu.Lock()
	if v < 0 {
		v = 0
	}
	if v > p.total {
		v = p.total
	}
	p.progress = v
	p.dirty = true
	p.mu.Unlock()
}

// Increment adds delta to the current progress value.
func (p *ProgressBar) Increment(delta float64) {
	p.mu.Lock()
	v := p.progress + delta
	if v < 0 {
		v = 0
	}
	if v > p.total {
		v = p.total
	}
	p.progress = v
	p.dirty = true
	p.mu.Unlock()
}

// Progress returns the current progress value.
func (p *ProgressBar) Progress() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.progress
}

// Total returns the configured maximum value.
func (p *ProgressBar) Total() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.total
}

// SetLabel updates the label text.
func (p *ProgressBar) SetLabel(label string) {
	p.mu.Lock()
	p.options.Label = label
	p.dirty = true
	p.mu.Unlock()
}

// Start begins indeterminate animation (no-op if already running).
func (p *ProgressBar) Start() {
	p.mu.Lock()
	if p.stopCh != nil {
		p.mu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	p.stopCh = stopCh
	speed := p.options.AnimationSpeed
	p.mu.Unlock()

	go func() {
		ticker := time.NewTicker(speed)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				p.mu.Lock()
				p.frame++
				p.dirty = true
				cb := p.options.OnTick
				p.mu.Unlock()
				if cb != nil {
					cb()
				}
			}
		}
	}()
}

// Stop halts any running indeterminate animation.
func (p *ProgressBar) Stop() {
	p.mu.Lock()
	if p.stopCh != nil {
		close(p.stopCh)
		p.stopCh = nil
	}
	p.mu.Unlock()
}

// IsDirty safely reports whether the progress bar needs re-rendering.
func (p *ProgressBar) IsDirty() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dirty
}

// MarkDirty safely marks the progress bar dirty.
func (p *ProgressBar) MarkDirty() {
	p.mu.Lock()
	p.dirty = true
	p.mu.Unlock()
}

// MarkClean safely clears the dirty flag.
func (p *ProgressBar) MarkClean() {
	p.mu.Lock()
	p.dirty = false
	p.mu.Unlock()
}

// Destroy stops any background animation timer and cleans up.
func (p *ProgressBar) Destroy() {
	p.Stop()
	p.BaseComponent.Destroy()
}

// Render returns an exact Size().Width × Size().Height frame.
func (p *ProgressBar) Render() string {
	p.mu.Lock()
	progress := p.progress
	total := p.total
	opts := p.options
	frame := p.frame
	w := p.size.Width
	h := p.size.Height
	p.dirty = false
	p.mu.Unlock()

	if w <= 0 || h <= 0 {
		return FitFrame(nil, w, h)
	}

	caps := p.theme.ColorCapabilities()
	colors := p.theme.CurrentTheme().Colors
	unicode := p.theme.UnicodeEnabled()

	fgColor := colors.Success
	if opts.Color != nil {
		fgColor = *opts.Color
	}
	emptyColor := colors.Muted
	if opts.EmptyColor != nil {
		emptyColor = *opts.EmptyColor
	}

	if opts.Style == ProgressStyleSpinner {
		frames := SpinnerFrames[SpinnerDots]
		if !unicode {
			frames = SpinnerFrames[SpinnerLine]
		}
		glyph := frames[frame%len(frames)]
		if caps > 0 {
			glyph = SetForegroundColor(fgColor) + glyph + Reset()
		}
		line := glyph
		if opts.Label != "" && boolOr(opts.ShowLabel, true) {
			line += " " + opts.Label
		}
		return FitFrame([]string{line}, w, h)
	}

	g := progressASCIIGlyphs
	if unicode {
		if sg, ok := progressStyleGlyphs[opts.Style]; ok {
			g = sg
		}
	}
	if opts.FillChar != "" {
		g.fill = opts.FillChar
	}
	if opts.EmptyChar != "" {
		g.empty = opts.EmptyChar
	}
	if opts.BarStart != "" {
		g.start = opts.BarStart
	}
	if opts.BarEnd != "" {
		g.end = opts.BarEnd
	}

	var suffix string
	pct := 0.0
	if total > 0 {
		pct = (progress / total) * 100
	}
	if !opts.Indeterminate {
		var parts []string
		if boolOr(opts.ShowPercentage, true) {
			parts = append(parts, fmt.Sprintf("%3.0f%%", pct))
		}
		if opts.ShowValue {
			parts = append(parts, fmt.Sprintf("%.0f/%.0f", progress, total))
		}
		if len(parts) > 0 {
			suffix = " " + strings.Join(parts, " ")
		}
	}

	barOverhead := VisibleLength(g.start) + VisibleLength(g.end) + VisibleLength(suffix)
	barWidth := max(1, w-barOverhead)

	var bar string
	if opts.Indeterminate {
		seg := max(1, barWidth/4)
		span := max(1, barWidth-seg+1)
		pos := frame % (span * 2)
		if pos >= span {
			pos = span*2 - 1 - pos
		}
		var b strings.Builder
		for i := 0; i < barWidth; i++ {
			if i >= pos && i < pos+seg {
				if caps > 0 {
					b.WriteString(SetForegroundColor(fgColor) + g.fill + Reset())
				} else {
					b.WriteString(g.fill)
				}
			} else {
				if caps > 0 {
					b.WriteString(SetForegroundColor(emptyColor) + g.empty + Reset())
				} else {
					b.WriteString(g.empty)
				}
			}
		}
		bar = b.String()
	} else {
		ratio := 0.0
		if total > 0 {
			ratio = progress / total
		}
		filled := int(ratio * float64(barWidth))
		if filled < 0 {
			filled = 0
		}
		if filled > barWidth {
			filled = barWidth
		}
		empty := barWidth - filled
		fillStr := strings.Repeat(g.fill, filled)
		emptyStr := strings.Repeat(g.empty, empty)
		if caps > 0 {
			if fillStr != "" {
				fillStr = SetForegroundColor(fgColor) + fillStr + Reset()
			}
			if emptyStr != "" {
				emptyStr = SetForegroundColor(emptyColor) + emptyStr + Reset()
			}
		}
		bar = fillStr + emptyStr
	}

	barLine := g.start + bar + g.end + suffix
	var lines []string
	if opts.Label != "" && boolOr(opts.ShowLabel, true) && h >= 2 {
		lines = []string{opts.Label, barLine}
	} else {
		lines = []string{barLine}
	}
	return FitFrame(lines, w, h)
}
