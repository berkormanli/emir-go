package widgets

import (
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// SplitOrientation controls how SplitPane arranges its two panes.
type SplitOrientation string

const (
	// SplitVertical draws a vertical divider (left/right panes).
	SplitVertical SplitOrientation = "vertical"
	// SplitHorizontal draws a horizontal divider (top/bottom panes).
	SplitHorizontal SplitOrientation = "horizontal"
)

// SplitPaneOptions configures a SplitPane container.
type SplitPaneOptions struct {
	Orientation SplitOrientation
	SplitRatio  float64 // 0..1 share for the first pane (default 0.5)
	MinRatio    float64
	MaxRatio    float64
	Resizable   *bool
	Collapsible *bool
	ShowHandle  *bool
	FirstPane   tui.Component
	SecondPane  tui.Component
}

// SplitPane splits space between two child panes separated by a 1-cell divider.
// Implements tui.Container so FocusManager cycles across both panes.
type SplitPane struct {
	tui.BaseComponent
	options         SplitPaneOptions
	first           tui.Component
	second          tui.Component
	collapsedFirst  bool
	collapsedSecond bool
	dragging        bool
	theme           *tui.ThemeManager
}

// NewSplitPane creates a SplitPane container.
func NewSplitPane(id string, opts ...SplitPaneOptions) *SplitPane {
	var cfg SplitPaneOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Orientation == "" {
		cfg.Orientation = SplitVertical
	}
	if cfg.MinRatio <= 0 {
		cfg.MinRatio = 0.1
	}
	if cfg.MaxRatio <= 0 {
		cfg.MaxRatio = 0.9
	}
	if cfg.SplitRatio <= 0 {
		cfg.SplitRatio = 0.5
	}
	cfg.SplitRatio = clampFloat(cfg.SplitRatio, cfg.MinRatio, cfg.MaxRatio)

	sp := &SplitPane{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 80, Height: 24}),
		options:       cfg,
		first:         cfg.FirstPane,
		second:        cfg.SecondPane,
		theme:         tui.DefaultThemeManager(),
	}
	sp.SetSize(sp.Size())
	sp.layout()
	return sp
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *SplitPane) SetSize(sz tui.Size) {
	s.BaseComponent.SetSize(sz)
	s.layout()
}

func (s *SplitPane) SetFirstPane(c tui.Component)  { s.first = c; s.layout(); s.MarkDirty() }
func (s *SplitPane) SetSecondPane(c tui.Component) { s.second = c; s.layout(); s.MarkDirty() }
func (s *SplitPane) FirstPane() tui.Component      { return s.first }
func (s *SplitPane) SecondPane() tui.Component     { return s.second }
func (s *SplitPane) SplitRatio() float64           { return s.options.SplitRatio }

func (s *SplitPane) SetSplitRatio(r float64) {
	s.options.SplitRatio = clampFloat(r, s.options.MinRatio, s.options.MaxRatio)
	s.layout()
	s.MarkDirty()
}

func (s *SplitPane) SwapPanes() {
	s.first, s.second = s.second, s.first
	s.collapsedFirst, s.collapsedSecond = s.collapsedSecond, s.collapsedFirst
	s.layout()
	s.MarkDirty()
}

func (s *SplitPane) CollapseFirst() {
	if !boolOpt(s.options.Collapsible, true) {
		return
	}
	s.collapsedFirst = !s.collapsedFirst
	if s.collapsedFirst {
		s.collapsedSecond = false
	}
	s.layout()
	s.MarkDirty()
}

func (s *SplitPane) CollapseSecond() {
	if !boolOpt(s.options.Collapsible, true) {
		return
	}
	s.collapsedSecond = !s.collapsedSecond
	if s.collapsedSecond {
		s.collapsedFirst = false
	}
	s.layout()
	s.MarkDirty()
}

func (s *SplitPane) ExpandAll() {
	s.collapsedFirst = false
	s.collapsedSecond = false
	s.layout()
	s.MarkDirty()
}

// Children implements tui.Container.
func (s *SplitPane) Children() []tui.Component {
	var out []tui.Component
	if s.first != nil && !s.collapsedFirst {
		out = append(out, s.first)
	}
	if s.second != nil && !s.collapsedSecond {
		out = append(out, s.second)
	}
	return out
}

// IsDirty recursively checks visible panes.
func (s *SplitPane) IsDirty() bool {
	if s.BaseComponent.IsDirty() {
		return true
	}
	for _, c := range s.Children() {
		if c.Visible() && c.IsDirty() {
			return true
		}
	}
	return false
}

func (s *SplitPane) computeLayout() (firstSz, secondSz, dividerPos int) {
	sz := s.Size()
	total := sz.Width
	if s.options.Orientation == SplitHorizontal {
		total = sz.Height
	}
	if s.first == nil || s.collapsedFirst {
		return 0, total, -1
	}
	if s.second == nil || s.collapsedSecond {
		return total, 0, -1
	}
	usable := max(0, total-1)
	firstSz = int(float64(usable) * s.options.SplitRatio)
	secondSz = usable - firstSz
	return firstSz, secondSz, firstSz
}

func (s *SplitPane) layout() {
	sz := s.Size()
	firstSz, secondSz, divPos := s.computeLayout()
	if s.options.Orientation == SplitVertical {
		if s.first != nil && !s.collapsedFirst {
			s.first.SetPosition(tui.Position{X: 0, Y: 0})
			s.first.SetSize(tui.Size{Width: firstSz, Height: sz.Height})
		}
		if s.second != nil && !s.collapsedSecond {
			x := 0
			if divPos >= 0 {
				x = divPos + 1
			}
			s.second.SetPosition(tui.Position{X: x, Y: 0})
			s.second.SetSize(tui.Size{Width: secondSz, Height: sz.Height})
		}
		return
	}
	if s.first != nil && !s.collapsedFirst {
		s.first.SetPosition(tui.Position{X: 0, Y: 0})
		s.first.SetSize(tui.Size{Width: sz.Width, Height: firstSz})
	}
	if s.second != nil && !s.collapsedSecond {
		y := 0
		if divPos >= 0 {
			y = divPos + 1
		}
		s.second.SetPosition(tui.Position{X: 0, Y: y})
		s.second.SetSize(tui.Size{Width: sz.Width, Height: secondSz})
	}
}

func (s *SplitPane) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil && boolOpt(s.options.Resizable, true) {
		_, _, divPos := s.computeLayout()
		pos := s.Position()
		sz := s.Size()
		if ev.Mouse.Action == tui.MouseRelease {
			if s.dragging {
				s.dragging = false
				return true
			}
		}
		if ev.Mouse.Action == tui.MousePress && ev.Mouse.Button == tui.MouseLeft && divPos >= 0 {
			if (s.options.Orientation == SplitVertical && ev.Mouse.X-pos.X == divPos) ||
				(s.options.Orientation == SplitHorizontal && ev.Mouse.Y-pos.Y == divPos) {
				s.dragging = true
				return true
			}
		}
		if ev.Mouse.Action == tui.MouseDrag && s.dragging {
			if s.options.Orientation == SplitVertical && sz.Width > 1 {
				s.SetSplitRatio(float64(ev.Mouse.X-pos.X) / float64(sz.Width-1))
			} else if s.options.Orientation == SplitHorizontal && sz.Height > 1 {
				s.SetSplitRatio(float64(ev.Mouse.Y-pos.Y) / float64(sz.Height-1))
			}
			return true
		}
	}

	if ev.Type == tui.EventKey && ev.Ctrl && !ev.Alt {
		switch ev.Key {
		case "left":
			if s.options.Orientation == SplitVertical && boolOpt(s.options.Resizable, true) {
				s.SetSplitRatio(s.options.SplitRatio - 0.05)
				return true
			}
		case "right":
			if s.options.Orientation == SplitVertical && boolOpt(s.options.Resizable, true) {
				s.SetSplitRatio(s.options.SplitRatio + 0.05)
				return true
			}
		case "up":
			if s.options.Orientation == SplitHorizontal && boolOpt(s.options.Resizable, true) {
				s.SetSplitRatio(s.options.SplitRatio - 0.05)
				return true
			}
		case "down":
			if s.options.Orientation == SplitHorizontal && boolOpt(s.options.Resizable, true) {
				s.SetSplitRatio(s.options.SplitRatio + 0.05)
				return true
			}
		case "1":
			s.CollapseFirst()
			return true
		case "2":
			s.CollapseSecond()
			return true
		case "s":
			s.SwapPanes()
			return true
		}
	}
	return false
}

func (s *SplitPane) Render() string {
	defer s.MarkClean()
	sz := s.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	s.layout()
	_, _, divPos := s.computeLayout()
	sb := tui.NewScreenBuffer(w, h)

	if s.first != nil && !s.collapsedFirst && s.first.Visible() {
		fp := s.first.Position()
		fs := s.first.Size()
		sb.Write(fp.X, fp.Y, s.first.Render(), &tui.Rect{X: fp.X, Y: fp.Y, Width: fs.Width, Height: fs.Height})
	}
	if s.second != nil && !s.collapsedSecond && s.second.Visible() {
		sp := s.second.Position()
		ss := s.second.Size()
		sb.Write(sp.X, sp.Y, s.second.Render(), &tui.Rect{X: sp.X, Y: sp.Y, Width: ss.Width, Height: ss.Height})
	}

	if divPos >= 0 {
		caps := s.theme.ColorCapabilities()
		colors := s.theme.CurrentTheme().Colors
		style := ""
		if caps > 0 {
			style = tui.SetForegroundColor(colors.Border)
		}
		showHandle := boolOpt(s.options.ShowHandle, true)
		if s.options.Orientation == SplitVertical {
			ch, handle := "│", "┃"
			if !s.theme.UnicodeEnabled() {
				ch, handle = "|", "#"
			}
			mid := h / 2
			for y := 0; y < h; y++ {
				g := ch
				if showHandle && y == mid {
					g = handle
				}
				sb.Write(divPos, y, style+g+tui.Reset(), nil)
			}
		} else {
			ch, handle := "─", "━"
			if !s.theme.UnicodeEnabled() {
				ch, handle = "-", "="
			}
			line := strings.Repeat(ch, w)
			if showHandle && w >= 3 {
				mid := w / 2
				line = strings.Repeat(ch, mid) + handle + strings.Repeat(ch, w-mid-1)
			}
			sb.Write(0, divPos, style+line+tui.Reset(), nil)
		}
	}

	return tui.FitFrame(sb.StyledLines(), w, h)
}
