package widgets

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// DiffViewMode selects unified or side-by-side rendering.
type DiffViewMode string

const (
	DiffUnified DiffViewMode = "unified"
	DiffSplit   DiffViewMode = "split"
)

// DiffLineType identifies context, addition, or removal lines.
type DiffLineType string

const (
	DiffContext DiffLineType = "context"
	DiffAdd     DiffLineType = "add"
	DiffRemove  DiffLineType = "remove"
)

// DiffLine represents a single line inside a DiffHunk.
type DiffLine struct {
	Type    DiffLineType
	Text    string
	OldLine int
	NewLine int
}

// DiffHunk groups related DiffLines with starting offsets.
type DiffHunk struct {
	OldStart int
	OldLines int
	NewStart int
	NewLines int
	Lines    []DiffLine
}

// DiffViewOptions configures a DiffView component.
type DiffViewOptions struct {
	Before          string
	After           string
	Hunks           []DiffHunk
	Mode            DiffViewMode
	Title           string
	ShowBorder      *bool
	BorderStyle     tui.BorderType
	ShowLineNumbers *bool
	ShowStats       *bool
	ContextLines    int
}

// ComputeLineDiff computes unified diff hunks between before and after using
// LCS with prefix/suffix trimming.
func ComputeLineDiff(before, after string, contextLines int) []DiffHunk {
	if before == after {
		return nil
	}
	if contextLines < 0 {
		contextLines = 3
	}
	a := strings.Split(strings.ReplaceAll(before, "\r\n", "\n"), "\n")
	b := strings.Split(strings.ReplaceAll(after, "\r\n", "\n"), "\n")

	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	var all []DiffLine
	for i := 0; i < prefix; i++ {
		all = append(all, DiffLine{Type: DiffContext, Text: a[i], OldLine: i + 1, NewLine: i + 1})
	}

	aMid := a[prefix : len(a)-suffix]
	bMid := b[prefix : len(b)-suffix]
	m, n := len(aMid), len(bMid)

	if m*n <= 250000 {
		dp := make([][]int, m+1)
		for i := range dp {
			dp[i] = make([]int, n+1)
		}
		for i := m - 1; i >= 0; i-- {
			for j := n - 1; j >= 0; j-- {
				if aMid[i] == bMid[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else if dp[i+1][j] >= dp[i][j+1] {
					dp[i][j] = dp[i+1][j]
				} else {
					dp[i][j] = dp[i][j+1]
				}
			}
		}
		i, j := 0, 0
		for i < m && j < n {
			if aMid[i] == bMid[j] {
				all = append(all, DiffLine{Type: DiffContext, Text: aMid[i], OldLine: prefix + i + 1, NewLine: prefix + j + 1})
				i++
				j++
			} else if dp[i+1][j] >= dp[i][j+1] {
				all = append(all, DiffLine{Type: DiffRemove, Text: aMid[i], OldLine: prefix + i + 1})
				i++
			} else {
				all = append(all, DiffLine{Type: DiffAdd, Text: bMid[j], NewLine: prefix + j + 1})
				j++
			}
		}
		for i < m {
			all = append(all, DiffLine{Type: DiffRemove, Text: aMid[i], OldLine: prefix + i + 1})
			i++
		}
		for j < n {
			all = append(all, DiffLine{Type: DiffAdd, Text: bMid[j], NewLine: prefix + j + 1})
			j++
		}
	} else {
		for i := 0; i < m; i++ {
			all = append(all, DiffLine{Type: DiffRemove, Text: aMid[i], OldLine: prefix + i + 1})
		}
		for j := 0; j < n; j++ {
			all = append(all, DiffLine{Type: DiffAdd, Text: bMid[j], NewLine: prefix + j + 1})
		}
	}

	for s := 0; s < suffix; s++ {
		ai := len(a) - suffix + s
		bi := len(b) - suffix + s
		all = append(all, DiffLine{Type: DiffContext, Text: a[ai], OldLine: ai + 1, NewLine: bi + 1})
	}

	// Slice into hunks around changed lines.
	var changed []int
	for i, l := range all {
		if l.Type != DiffContext {
			changed = append(changed, i)
		}
	}
	if len(changed) == 0 {
		return nil
	}

	var hunks []DiffHunk
	start := max(0, changed[0]-contextLines)
	end := min(len(all), changed[0]+contextLines+1)
	for _, idx := range changed[1:] {
		if idx-contextLines <= end {
			end = min(len(all), idx+contextLines+1)
			continue
		}
		hunks = append(hunks, buildHunk(all[start:end]))
		start = max(0, idx-contextLines)
		end = min(len(all), idx+contextLines+1)
	}
	hunks = append(hunks, buildHunk(all[start:end]))
	return hunks
}

func buildHunk(lines []DiffLine) DiffHunk {
	h := DiffHunk{Lines: slices.Clone(lines)}
	for _, l := range lines {
		if l.OldLine > 0 {
			if h.OldStart == 0 {
				h.OldStart = l.OldLine
			}
			h.OldLines++
		}
		if l.NewLine > 0 {
			if h.NewStart == 0 {
				h.NewStart = l.NewLine
			}
			h.NewLines++
		}
	}
	return h
}

// DiffView renders unified or side-by-side diffs with scrolling and stats.
type DiffView struct {
	tui.BaseComponent
	hunks     []DiffHunk
	options   DiffViewOptions
	mode      DiffViewMode
	scrollY   int
	theme     *tui.ThemeManager
}

// NewDiffView creates a DiffView component.
func NewDiffView(id string, opts ...DiffViewOptions) *DiffView {
	var cfg DiffViewOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Mode == "" {
		cfg.Mode = DiffUnified
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderRounded
	}
	if cfg.ContextLines == 0 {
		cfg.ContextLines = 3
	}
	dv := &DiffView{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 80, Height: 20}),
		options:       cfg,
		mode:          cfg.Mode,
		theme:         tui.DefaultThemeManager(),
	}
	if len(cfg.Hunks) > 0 {
		dv.hunks = slices.Clone(cfg.Hunks)
	} else {
		dv.hunks = ComputeLineDiff(cfg.Before, cfg.After, cfg.ContextLines)
	}
	return dv
}

func (d *DiffView) SetTexts(before, after string) {
	d.hunks = ComputeLineDiff(before, after, d.options.ContextLines)
	d.scrollY = 0
	d.MarkDirty()
}

func (d *DiffView) SetHunks(hunks []DiffHunk) {
	d.hunks = slices.Clone(hunks)
	d.scrollY = 0
	d.MarkDirty()
}

func (d *DiffView) SetMode(mode DiffViewMode) {
	if mode != DiffSplit {
		mode = DiffUnified
	}
	d.mode = mode
	d.MarkDirty()
}

func (d *DiffView) Mode() DiffViewMode { return d.mode }

// Stats returns total added and removed line counts.
func (d *DiffView) Stats() (added, removed int) {
	for _, h := range d.hunks {
		for _, l := range h.Lines {
			switch l.Type {
			case DiffAdd:
				added++
			case DiffRemove:
				removed++
			}
		}
	}
	return added, removed
}

func (d *DiffView) hasBorder() bool {
	return boolOpt(d.options.ShowBorder, true) && d.options.BorderStyle != tui.BorderNone
}

func (d *DiffView) buildRows(innerW int) []string {
	caps := d.theme.ColorCapabilities()
	colors := d.theme.CurrentTheme().Colors
	showNums := boolOpt(d.options.ShowLineNumbers, true)
	var rows []string

	if d.mode == DiffSplit {
		colW := max(1, (innerW-3)/2)
		sep := " │ "
		if !d.theme.UnicodeEnabled() {
			sep = " | "
		}
		for _, h := range d.hunks {
			hdr := fmt.Sprintf("@@ -%d,%d +%d,%d @@", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
			if caps > 0 {
				hdr = tui.SetForegroundColor(colors.Info) + hdr + tui.Reset()
			}
			rows = append(rows, tui.Fit(hdr, innerW))
			var removes, adds []DiffLine
			flushPairs := func() {
				n := max(len(removes), len(adds))
				for i := 0; i < n; i++ {
					left := strings.Repeat(" ", colW)
					right := strings.Repeat(" ", colW)
					if i < len(removes) {
						txt := removes[i].Text
						if showNums {
							txt = fmt.Sprintf("%3d %s", removes[i].OldLine, txt)
						}
						left = tui.Fit(txt, colW)
						if caps > 0 {
							left = tui.SetForegroundColor(colors.Error) + left + tui.Reset()
						}
					}
					if i < len(adds) {
						txt := adds[i].Text
						if showNums {
							txt = fmt.Sprintf("%3d %s", adds[i].NewLine, txt)
						}
						right = tui.Fit(txt, colW)
						if caps > 0 {
							right = tui.SetForegroundColor(colors.Success) + right + tui.Reset()
						}
					}
					rows = append(rows, left+sep+right)
				}
				removes, adds = nil, nil
			}
			for _, l := range h.Lines {
				switch l.Type {
				case DiffRemove:
					removes = append(removes, l)
				case DiffAdd:
					adds = append(adds, l)
				default:
					flushPairs()
					txt := l.Text
					lStr, rStr := txt, txt
					if showNums {
						lStr = fmt.Sprintf("%3d %s", l.OldLine, txt)
						rStr = fmt.Sprintf("%3d %s", l.NewLine, txt)
					}
					rows = append(rows, tui.Fit(lStr, colW)+sep+tui.Fit(rStr, colW))
				}
			}
			flushPairs()
		}
		return rows
	}

	// Unified mode.
	for _, h := range d.hunks {
		hdr := fmt.Sprintf("@@ -%d,%d +%d,%d @@", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
		if caps > 0 {
			hdr = tui.SetForegroundColor(colors.Info) + hdr + tui.Reset()
		}
		rows = append(rows, tui.Fit(hdr, innerW))
		for _, l := range h.Lines {
			sign := " "
			col := -1
			if l.Type == DiffAdd {
				sign = "+"
				col = colors.Success
			} else if l.Type == DiffRemove {
				sign = "-"
				col = colors.Error
			}
			nums := ""
			if showNums {
				oStr, nStr := "   ", "   "
				if l.OldLine > 0 {
					oStr = fmt.Sprintf("%3d", l.OldLine)
				}
				if l.NewLine > 0 {
					nStr = fmt.Sprintf("%3d", l.NewLine)
				}
				nums = oStr + " " + nStr + " "
			}
			raw := tui.Fit(nums+sign+l.Text, innerW)
			if caps > 0 && col >= 0 {
				raw = tui.SetForegroundColor(col) + raw + tui.Reset()
			}
			rows = append(rows, raw)
		}
	}
	return rows
}

func (d *DiffView) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MouseScroll {
		if ev.Mouse.Button == tui.MouseWheelUp && d.scrollY > 0 {
			d.scrollY--
			d.MarkDirty()
		} else if ev.Mouse.Button == tui.MouseWheelDown {
			d.scrollY++
			d.MarkDirty()
		}
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "up", "k":
		if d.scrollY > 0 {
			d.scrollY--
			d.MarkDirty()
		}
		return true
	case "down", "j":
		d.scrollY++
		d.MarkDirty()
		return true
	case "home":
		d.scrollY = 0
		d.MarkDirty()
		return true
	case "m":
		if d.mode == DiffUnified {
			d.SetMode(DiffSplit)
		} else {
			d.SetMode(DiffUnified)
		}
		return true
	}
	return false
}

func (d *DiffView) Render() string {
	defer d.MarkClean()
	sz := d.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	caps := d.theme.ColorCapabilities()
	colors := d.theme.CurrentTheme().Colors
	border := d.hasBorder() && w >= 2 && h >= 2
	innerW, innerH := w, h
	if border {
		innerW = w - 2
		innerH = h - 2
	}

	rows := d.buildRows(innerW)
	if len(rows) == 0 {
		rows = []string{tui.Fit("(no differences)", innerW)}
	}
	maxOff := max(0, len(rows)-innerH)
	if d.scrollY > maxOff {
		d.scrollY = maxOff
	}

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	if border {
		chars = d.theme.EffectiveBorderChars(d.options.BorderStyle)
		if caps > 0 {
			col := colors.Border
			if d.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		title := d.options.Title
		if boolOpt(d.options.ShowStats, true) {
			add, rem := d.Stats()
			stats := fmt.Sprintf("+%d -%d", add, rem)
			if title != "" {
				title += " " + stats
			} else {
				title = stats
			}
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if title != "" && innerW >= 2 {
			t := tui.Truncate(" "+title+" ", innerW, "")
			tw := tui.VisibleLength(t)
			padL := 1
			if innerW <= tw {
				padL = 0
			}
			padR := max(0, innerW-padL-tw)
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)
	}

	for r := 0; r < innerH; r++ {
		idx := d.scrollY + r
		row := strings.Repeat(" ", innerW)
		if idx < len(rows) {
			row = tui.Fit(rows[idx], innerW)
		}
		if border {
			lines = append(lines, bStart+chars.Vertical+bEnd+row+bStart+chars.Vertical+bEnd)
		} else {
			lines = append(lines, row)
		}
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}
	return tui.FitFrame(lines, w, h)
}
