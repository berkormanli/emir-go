package widgets

import (
	"math"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// VirtualizedLogOptions configures a high-volume bounded ring log view.
type VirtualizedLogOptions struct {
	MaxLines      int
	FollowTail    *bool
	ShowScrollbar *bool
}

// VirtualizedLog renders only the visible lines from a large bounded log buffer.
type VirtualizedLog struct {
	tui.BaseComponent
	lines      []string
	filtered   []string
	filter     string
	maxLines   int
	followTail bool
	showBar    bool
	scrollOff  int
	theme      *tui.ThemeManager
}

// NewVirtualizedLog creates a VirtualizedLog component.
func NewVirtualizedLog(id string, opts ...VirtualizedLogOptions) *VirtualizedLog {
	var cfg VirtualizedLogOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.MaxLines <= 0 {
		cfg.MaxLines = 50000
	}
	return &VirtualizedLog{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 80, Height: 20}),
		maxLines:      cfg.MaxLines,
		followTail:    boolOpt(cfg.FollowTail, true),
		showBar:       boolOpt(cfg.ShowScrollbar, true),
		theme:         tui.DefaultThemeManager(),
	}
}

func (vl *VirtualizedLog) Append(line string) {
	vl.lines = append(vl.lines, line)
	if len(vl.lines) > vl.maxLines {
		vl.lines = vl.lines[len(vl.lines)-vl.maxLines:]
	}
	if vl.filter == "" || strings.Contains(strings.ToLower(line), vl.filter) {
		vl.filtered = append(vl.filtered, line)
		if len(vl.filtered) > vl.maxLines {
			vl.filtered = vl.filtered[len(vl.filtered)-vl.maxLines:]
		}
	}
	if vl.followTail {
		vl.scrollOff = max(0, len(vl.filtered)-vl.Size().Height)
	}
	vl.MarkDirty()
}

func (vl *VirtualizedLog) AppendLines(lines []string) {
	for _, l := range lines {
		vl.Append(l)
	}
}

func (vl *VirtualizedLog) Clear() {
	vl.lines = nil
	vl.filtered = nil
	vl.scrollOff = 0
	vl.MarkDirty()
}

func (vl *VirtualizedLog) Len() int { return len(vl.filtered) }

func (vl *VirtualizedLog) SetFilter(substr string) {
	vl.filter = strings.ToLower(substr)
	vl.filtered = vl.filtered[:0]
	for _, l := range vl.lines {
		if vl.filter == "" || strings.Contains(strings.ToLower(l), vl.filter) {
			vl.filtered = append(vl.filtered, l)
		}
	}
	vl.scrollOff = max(0, len(vl.filtered)-vl.Size().Height)
	vl.MarkDirty()
}

func (vl *VirtualizedLog) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey {
		return false
	}
	h := max(1, vl.Size().Height)
	maxOff := max(0, len(vl.filtered)-h)
	switch ev.Key {
	case "up", "k":
		vl.scrollOff = max(0, vl.scrollOff-1)
		vl.followTail = vl.scrollOff == maxOff
		vl.MarkDirty()
		return true
	case "down", "j":
		vl.scrollOff = min(maxOff, vl.scrollOff+1)
		vl.followTail = vl.scrollOff == maxOff
		vl.MarkDirty()
		return true
	case "home":
		vl.scrollOff = 0
		vl.followTail = false
		vl.MarkDirty()
		return true
	case "end":
		vl.scrollOff = maxOff
		vl.followTail = true
		vl.MarkDirty()
		return true
	}
	return false
}

func (vl *VirtualizedLog) Render() string {
	defer vl.MarkClean()
	sz := vl.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	barW := 0
	if vl.showBar && w > 1 {
		barW = 1
	}
	textW := w - barW
	thumbStart, thumbSize := 0, h
	if barW > 0 && len(vl.filtered) > h {
		thumbSize = max(1, int(math.Round(float64(h*h)/float64(len(vl.filtered)))))
		maxOff := max(1, len(vl.filtered)-h)
		thumbStart = int(math.Round(float64(vl.scrollOff) / float64(maxOff) * float64(h-thumbSize)))
	}
	thumbChar, trackChar := "█", "░"
	if !vl.theme.UnicodeEnabled() {
		thumbChar, trackChar = "#", "|"
	}

	out := make([]string, h)
	for r := 0; r < h; r++ {
		idx := vl.scrollOff + r
		row := strings.Repeat(" ", textW)
		if idx < len(vl.filtered) {
			row = tui.Fit(vl.filtered[idx], textW)
		}
		if barW > 0 {
			bar := " "
			if len(vl.filtered) > h {
				if r >= thumbStart && r < thumbStart+thumbSize {
					bar = thumbChar
				} else {
					bar = trackChar
				}
			}
			row += bar
		}
		out[r] = row
	}
	return tui.FitFrame(out, w, h)
}
