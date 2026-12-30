package widgets

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/berkormanli/emir-go/tui"
)

// LogLevel represents log entry severity.
type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
	LogFatal
)

func (l LogLevel) String() string {
	switch l {
	case LogDebug:
		return "DEBUG"
	case LogInfo:
		return "INFO"
	case LogWarn:
		return "WARN"
	case LogError:
		return "ERROR"
	case LogFatal:
		return "FATAL"
	default:
		return "LOG"
	}
}

// LogEntry represents one line in LogViewer.
type LogEntry struct {
	Timestamp time.Time
	Level     LogLevel
	Source    string
	Message   string
}

// LogViewerOptions configures a LogViewer.
type LogViewerOptions struct {
	MaxLines      int
	FollowTail    *bool
	ShowTimestamp *bool
	ShowSource    bool
	ShowLevel     *bool
	MinLevel      LogLevel
	SearchTerm    string
	CaseSensitive bool
}

// LogViewer renders a bounded, filterable, searchable log stream with
// follow-tail scrolling.
type LogViewer struct {
	tui.BaseComponent
	entries   []LogEntry
	filtered  []LogEntry
	options   LogViewerOptions
	scrollOff int
	theme     *tui.ThemeManager
}

// NewLogViewer creates a LogViewer component.
func NewLogViewer(id string, opts ...LogViewerOptions) *LogViewer {
	var cfg LogViewerOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.MaxLines <= 0 {
		cfg.MaxLines = 1000
	}
	return &LogViewer{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 80, Height: 20}),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
}

// AddLog appends an entry, enforces MaxLines, updates filtering, and tails if enabled.
func (lv *LogViewer) AddLog(entry LogEntry) {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}
	lv.entries = append(lv.entries, entry)
	if len(lv.entries) > lv.options.MaxLines {
		lv.entries = lv.entries[len(lv.entries)-lv.options.MaxLines:]
	}
	lv.applyFilter()
	if boolOpt(lv.options.FollowTail, true) {
		lv.scrollOff = max(0, len(lv.filtered)-lv.Size().Height)
	}
	lv.MarkDirty()
}

func (lv *LogViewer) Clear() {
	lv.entries = nil
	lv.filtered = nil
	lv.scrollOff = 0
	lv.MarkDirty()
}

func (lv *LogViewer) SetMinLevel(level LogLevel) {
	lv.options.MinLevel = level
	lv.applyFilter()
	lv.MarkDirty()
}

func (lv *LogViewer) SetSearchTerm(term string) {
	lv.options.SearchTerm = term
	lv.applyFilter()
	lv.MarkDirty()
}

func (lv *LogViewer) Entries() []LogEntry         { return slices.Clone(lv.entries) }
func (lv *LogViewer) FilteredEntries() []LogEntry { return slices.Clone(lv.filtered) }

func (lv *LogViewer) applyFilter() {
	term := lv.options.SearchTerm
	if !lv.options.CaseSensitive {
		term = strings.ToLower(term)
	}
	lv.filtered = lv.filtered[:0]
	for _, e := range lv.entries {
		if e.Level < lv.options.MinLevel {
			continue
		}
		if term != "" {
			hay := e.Message + " " + e.Source
			if !lv.options.CaseSensitive {
				hay = strings.ToLower(hay)
			}
			if !strings.Contains(hay, term) {
				continue
			}
		}
		lv.filtered = append(lv.filtered, e)
	}
	maxOff := max(0, len(lv.filtered)-lv.Size().Height)
	if lv.scrollOff > maxOff {
		lv.scrollOff = maxOff
	}
}

func (lv *LogViewer) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MouseScroll {
		if ev.Mouse.Button == tui.MouseWheelUp && lv.scrollOff > 0 {
			lv.scrollOff--
			lv.MarkDirty()
		} else if ev.Mouse.Button == tui.MouseWheelDown && lv.scrollOff < max(0, len(lv.filtered)-lv.Size().Height) {
			lv.scrollOff++
			lv.MarkDirty()
		}
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}
	maxOff := max(0, len(lv.filtered)-lv.Size().Height)
	switch ev.Key {
	case "up", "k":
		if lv.scrollOff > 0 {
			lv.scrollOff--
			lv.MarkDirty()
		}
		return true
	case "down", "j":
		if lv.scrollOff < maxOff {
			lv.scrollOff++
			lv.MarkDirty()
		}
		return true
	case "home":
		lv.scrollOff = 0
		lv.MarkDirty()
		return true
	case "end":
		lv.scrollOff = maxOff
		lv.MarkDirty()
		return true
	case "pageup":
		lv.scrollOff = max(0, lv.scrollOff-max(1, lv.Size().Height))
		lv.MarkDirty()
		return true
	case "pagedown":
		lv.scrollOff = min(maxOff, lv.scrollOff+max(1, lv.Size().Height))
		lv.MarkDirty()
		return true
	}
	return false
}

func (lv *LogViewer) formatEntry(e LogEntry, width int) string {
	caps := lv.theme.ColorCapabilities()
	colors := lv.theme.CurrentTheme().Colors
	var parts []string
	if boolOpt(lv.options.ShowTimestamp, true) {
		ts := e.Timestamp.Format("15:04:05")
		if caps > 0 {
			ts = tui.Dim() + ts + tui.Reset()
		}
		parts = append(parts, ts)
	}
	if boolOpt(lv.options.ShowLevel, true) {
		lvl := fmt.Sprintf("%-5s", e.Level.String())
		if caps > 0 {
			col := colors.TextSecondary
			switch e.Level {
			case LogInfo:
				col = colors.Info
			case LogWarn:
				col = colors.Warning
			case LogError, LogFatal:
				col = colors.Error
			}
			lvl = tui.Bold() + tui.SetForegroundColor(col) + lvl + tui.Reset()
		}
		parts = append(parts, lvl)
	}
	if lv.options.ShowSource && e.Source != "" {
		src := "[" + e.Source + "]"
		if caps > 0 {
			src = tui.SetForegroundColor(colors.Secondary) + src + tui.Reset()
		}
		parts = append(parts, src)
	}
	parts = append(parts, e.Message)
	return tui.Fit(strings.Join(parts, " "), width)
}

func (lv *LogViewer) Render() string {
	defer lv.MarkClean()
	sz := lv.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	lines := make([]string, h)
	for r := 0; r < h; r++ {
		idx := lv.scrollOff + r
		if idx < len(lv.filtered) {
			lines[r] = lv.formatEntry(lv.filtered[idx], w)
		} else {
			lines[r] = strings.Repeat(" ", w)
		}
	}
	return tui.FitFrame(lines, w, h)
}
