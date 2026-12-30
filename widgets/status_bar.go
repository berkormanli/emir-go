package widgets

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// StatusItem describes a single segment in a StatusBar.
type StatusItem struct {
	ID       string
	Text     string
	Icon     string
	Position string // "left" (default), "center", or "right"
	Color    *int
	Priority int // Higher priority survives narrow widths.
	Action   func()
}

// StatusBarOptions configures a StatusBar.
type StatusBarOptions struct {
	Items           []StatusItem
	ShowProgressBar bool
	ProgressLabel   string
	Clickable       bool
}

type placedStatus struct {
	item   StatusItem
	x0, x1 int
}

// StatusBar is a non-focusable single-line status bar with left, center, and
// right sections, priority dropping on narrow terminals, and an optional inline
// progress bar.
type StatusBar struct {
	tui.BaseComponent
	items      []StatusItem
	options    StatusBarOptions
	progress   float64
	lastPlaced []placedStatus
	theme      *tui.ThemeManager
}

// NewStatusBar creates a StatusBar component.
func NewStatusBar(id string, opts ...StatusBarOptions) *StatusBar {
	var cfg StatusBarOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	sb := &StatusBar{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 80, Height: 1}),
		items:         slices.Clone(cfg.Items),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	sb.SetFocusable(false)
	return sb
}

func (s *StatusBar) SetItems(items []StatusItem) {
	s.items = slices.Clone(items)
	s.MarkDirty()
}

func (s *StatusBar) AddItem(item StatusItem) {
	s.items = append(s.items, item)
	s.MarkDirty()
}

func (s *StatusBar) UpdateItem(id, text string) bool {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Text = text
			s.MarkDirty()
			return true
		}
	}
	return false
}

func (s *StatusBar) RemoveItem(id string) bool {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			s.MarkDirty()
			return true
		}
	}
	return false
}

// SetProgress sets the inline progress bar percentage (0..100).
func (s *StatusBar) SetProgress(pct float64) {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	s.progress = pct
	s.MarkDirty()
}

func (s *StatusBar) HandleInput(ev tui.InputEvent) bool {
	if !s.options.Clickable || ev.Type != tui.EventMouse || ev.Mouse == nil ||
		ev.Mouse.Action != tui.MousePress || ev.Mouse.Button != tui.MouseLeft {
		return false
	}
	rx := ev.Mouse.X - s.Position().X
	for _, p := range s.lastPlaced {
		if rx >= p.x0 && rx < p.x1 && p.item.Action != nil {
			p.item.Action()
			return true
		}
	}
	return false
}

func (s *StatusBar) renderSection(items []StatusItem, caps int, colors tui.ColorScheme) (string, int) {
	parts := make([]string, 0, len(items))
	w := 0
	for i, it := range items {
		raw := it.Text
		if it.Icon != "" {
			raw = it.Icon + " " + raw
		}
		rw := tui.VisibleLength(raw)
		if i > 0 {
			w += 2
		}
		w += rw
		if caps > 0 && it.Color != nil {
			parts = append(parts, tui.SetForegroundColor(*it.Color)+raw+tui.Reset())
		} else {
			parts = append(parts, raw)
		}
	}
	return strings.Join(parts, "  "), w
}

func (s *StatusBar) Render() string {
	defer s.MarkClean()
	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := s.theme.ColorCapabilities()
	colors := s.theme.CurrentTheme().Colors
	active := slices.Clone(s.items)

	// Partition into left/center/right and drop lowest-priority items until fit.
	var left, center, right []StatusItem
	var ls, cs, rs string
	var lw, cw, rw int
	barStr := ""
	barW := 0
	if s.options.ShowProgressBar {
		fillChar, emptyChar := "█", "░"
		if !s.theme.UnicodeEnabled() {
			fillChar, emptyChar = "#", "-"
		}
		const bw = 10
		filled := int(s.progress / 100 * bw)
		bar := "[" + strings.Repeat(fillChar, filled) + strings.Repeat(emptyChar, bw-filled) + fmt.Sprintf("] %.0f%%", s.progress)
		if s.options.ProgressLabel != "" {
			bar = s.options.ProgressLabel + " " + bar
		}
		barStr = bar
		barW = tui.VisibleLength(barStr)
	}

	for {
		left, center, right = nil, nil, nil
		for _, it := range active {
			switch it.Position {
			case "center":
				center = append(center, it)
			case "right":
				right = append(right, it)
			default:
				left = append(left, it)
			}
		}
		ls, lw = s.renderSection(left, caps, colors)
		cs, cw = s.renderSection(center, caps, colors)
		rs, rw = s.renderSection(right, caps, colors)
		if barW > 0 {
			if rs != "" {
				rs = barStr + "  " + rs
				rw += barW + 2
			} else {
				rs = barStr
				rw = barW
			}
		}
		gaps := 0
		if lw > 0 && cw > 0 {
			gaps += 2
		}
		if cw > 0 && rw > 0 {
			gaps += 2
		} else if lw > 0 && rw > 0 {
			gaps += 2
		}
		if lw+cw+rw+gaps <= w || len(active) == 0 {
			break
		}
		drop := 0
		for i := 1; i < len(active); i++ {
			if active[i].Priority < active[drop].Priority {
				drop = i
			}
		}
		active = append(active[:drop], active[drop+1:]...)
	}

	// Build line and record clickable spans.
	s.lastPlaced = s.lastPlaced[:0]
	var out strings.Builder
	out.WriteString(ls)
	pos := lw
	for _, it := range left {
		iw := tui.VisibleLength(it.Text)
		if it.Icon != "" {
			iw += tui.VisibleLength(it.Icon) + 1
		}
		s.lastPlaced = append(s.lastPlaced, placedStatus{item: it, x0: 0, x1: iw})
	}
	if cw > 0 {
		centerStart := max(pos+2, (w-cw)/2)
		if pos == 0 {
			centerStart = max(0, (w-cw)/2)
		}
		if centerStart > pos {
			out.WriteString(strings.Repeat(" ", centerStart-pos))
			pos = centerStart
		}
		out.WriteString(cs)
		pos += cw
	}
	if rw > 0 {
		rightStart := max(pos, w-rw)
		if rightStart > pos {
			out.WriteString(strings.Repeat(" ", rightStart-pos))
			pos = rightStart
		}
		out.WriteString(rs)
	}

	line := tui.Fit(out.String(), w)
	if caps > 0 {
		line = tui.SetBackgroundColor(colors.Border) + tui.SetForegroundColor(colors.TextPrimary) + line + tui.Reset()
	}
	return tui.FitFrame([]string{line}, w, h)
}
