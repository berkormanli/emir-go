package widgets

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// JSONViewerOptions configures a JSONViewer component.
type JSONViewerOptions struct {
	Data               any
	JSONString         string
	Title              string
	ShowBorder         *bool
	BorderStyle        tui.BorderType
	DefaultExpandDepth int
	IndentSize         int
	OnSelect           func(path string, value any)
}

type jsonRow struct {
	path        string
	key         string
	value       any
	depth       int
	isContainer bool
	isArray     bool
	childCount  int
}

// JSONViewer is a collapsible interactive JSON tree viewer with syntax coloring.
type JSONViewer struct {
	tui.BaseComponent
	data       any
	parseErr   string
	expanded   map[string]bool
	rows       []jsonRow
	cursor     int
	scrollOff  int
	options    JSONViewerOptions
	theme      *tui.ThemeManager
}

// NewJSONViewer creates a JSONViewer component.
func NewJSONViewer(id string, opts ...JSONViewerOptions) *JSONViewer {
	var cfg JSONViewerOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderRounded
	}
	if cfg.IndentSize <= 0 {
		cfg.IndentSize = 2
	}
	if cfg.DefaultExpandDepth <= 0 {
		cfg.DefaultExpandDepth = 2
	}
	jv := &JSONViewer{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 18}),
		options:       cfg,
		expanded:      make(map[string]bool),
		theme:         tui.DefaultThemeManager(),
	}
	if cfg.JSONString != "" {
		_ = jv.SetJSON(cfg.JSONString)
	} else {
		jv.SetData(cfg.Data)
	}
	return jv
}

func (j *JSONViewer) SetData(data any) {
	j.data = data
	j.parseErr = ""
	j.expanded = make(map[string]bool)
	j.expandToDepth("$", data, 0, j.options.DefaultExpandDepth)
	j.cursor = 0
	j.scrollOff = 0
	j.rebuild()
	j.MarkDirty()
}

func (j *JSONViewer) SetJSON(raw string) error {
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		j.data = nil
		j.parseErr = err.Error()
		j.rows = nil
		j.MarkDirty()
		return err
	}
	j.SetData(parsed)
	return nil
}

func (j *JSONViewer) expandToDepth(path string, v any, depth, maxDepth int) {
	if depth >= maxDepth {
		return
	}
	switch x := v.(type) {
	case map[string]any:
		j.expanded[path] = true
		for k, child := range x {
			cp := path + "." + k
			j.expandToDepth(cp, child, depth+1, maxDepth)
		}
	case []any:
		j.expanded[path] = true
		for i, child := range x {
			cp := fmt.Sprintf("%s[%d]", path, i)
			j.expandToDepth(cp, child, depth+1, maxDepth)
		}
	}
}

func (j *JSONViewer) Expand(path string) {
	j.expanded[path] = true
	j.rebuild()
	j.MarkDirty()
}

func (j *JSONViewer) Collapse(path string) {
	delete(j.expanded, path)
	j.rebuild()
	j.MarkDirty()
}

func (j *JSONViewer) Toggle(path string) {
	if j.expanded[path] {
		j.Collapse(path)
	} else {
		j.Expand(path)
	}
}

func (j *JSONViewer) ExpandAll() {
	j.expandToDepth("$", j.data, 0, 100)
	j.rebuild()
	j.MarkDirty()
}

func (j *JSONViewer) CollapseAll() {
	j.expanded = map[string]bool{"$": true}
	j.cursor = 0
	j.scrollOff = 0
	j.rebuild()
	j.MarkDirty()
}

func (j *JSONViewer) SelectedPath() string {
	if j.cursor < 0 || j.cursor >= len(j.rows) {
		return ""
	}
	return j.rows[j.cursor].path
}

func (j *JSONViewer) SelectedValue() any {
	if j.cursor < 0 || j.cursor >= len(j.rows) {
		return nil
	}
	return j.rows[j.cursor].value
}

func (j *JSONViewer) rebuild() {
	j.rows = j.rows[:0]
	if j.parseErr != "" {
		return
	}
	j.walk("$", "", j.data, 0)
	if j.cursor >= len(j.rows) {
		j.cursor = max(0, len(j.rows)-1)
	}
}

func (j *JSONViewer) walk(path, key string, v any, depth int) {
	switch x := v.(type) {
	case map[string]any:
		j.rows = append(j.rows, jsonRow{
			path: path, key: key, value: v, depth: depth,
			isContainer: true, isArray: false, childCount: len(x),
		})
		if j.expanded[path] {
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				j.walk(path+"."+k, k, x[k], depth+1)
			}
		}
	case []any:
		j.rows = append(j.rows, jsonRow{
			path: path, key: key, value: v, depth: depth,
			isContainer: true, isArray: true, childCount: len(x),
		})
		if j.expanded[path] {
			for i, child := range x {
				j.walk(fmt.Sprintf("%s[%d]", path, i), fmt.Sprintf("[%d]", i), child, depth+1)
			}
		}
	default:
		j.rows = append(j.rows, jsonRow{
			path: path, key: key, value: v, depth: depth,
		})
	}
}

func (j *JSONViewer) hasBorder() bool {
	return boolOpt(j.options.ShowBorder, true) && j.options.BorderStyle != tui.BorderNone
}

func (j *JSONViewer) bodyHeight() int {
	h := j.Size().Height
	if j.hasBorder() {
		h -= 2
	}
	return max(0, h)
}

func (j *JSONViewer) ensureVisible() {
	bh := j.bodyHeight()
	if bh <= 0 {
		return
	}
	if j.cursor < j.scrollOff {
		j.scrollOff = j.cursor
	} else if j.cursor >= j.scrollOff+bh {
		j.scrollOff = j.cursor - bh + 1
	}
}

func (j *JSONViewer) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey || len(j.rows) == 0 {
		return false
	}
	cur := j.rows[j.cursor]
	switch ev.Key {
	case "up", "k":
		if j.cursor > 0 {
			j.cursor--
			j.ensureVisible()
			j.MarkDirty()
		}
		return true
	case "down", "j":
		if j.cursor < len(j.rows)-1 {
			j.cursor++
			j.ensureVisible()
			j.MarkDirty()
		}
		return true
	case "right", "l":
		if cur.isContainer && !j.expanded[cur.path] {
			j.Expand(cur.path)
			return true
		}
	case "left", "h":
		if cur.isContainer && j.expanded[cur.path] {
			j.Collapse(cur.path)
			return true
		}
	case "enter", "space", " ":
		if cur.isContainer {
			j.Toggle(cur.path)
		}
		if ev.Key == "enter" && j.options.OnSelect != nil {
			j.options.OnSelect(cur.path, cur.value)
		}
		return true
	case "e":
		j.ExpandAll()
		return true
	case "c":
		j.CollapseAll()
		return true
	}
	return false
}

func (j *JSONViewer) formatPrimitive(v any, caps int, colors tui.ColorScheme) string {
	switch x := v.(type) {
	case nil:
		if caps > 0 {
			return tui.Dim() + "null" + tui.Reset()
		}
		return "null"
	case bool:
		s := fmt.Sprintf("%t", x)
		if caps > 0 {
			return tui.SetForegroundColor(colors.Warning) + s + tui.Reset()
		}
		return s
	case float64, int:
		s := fmt.Sprint(x)
		if caps > 0 {
			return tui.SetForegroundColor(colors.Info) + s + tui.Reset()
		}
		return s
	case string:
		s := fmt.Sprintf("%q", x)
		if caps > 0 {
			return tui.SetForegroundColor(colors.Success) + s + tui.Reset()
		}
		return s
	default:
		return fmt.Sprint(x)
	}
}

func (j *JSONViewer) Render() string {
	defer j.MarkClean()
	sz := j.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	j.ensureVisible()

	caps := j.theme.ColorCapabilities()
	colors := j.theme.CurrentTheme().Colors
	uni := j.theme.UnicodeEnabled()
	border := j.hasBorder() && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}
	bh := j.bodyHeight()

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	if border {
		chars = j.theme.EffectiveBorderChars(j.options.BorderStyle)
		if caps > 0 {
			col := colors.Border
			if j.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if j.options.Title != "" && innerW >= 2 {
			t := tui.Truncate(" "+j.options.Title+" ", innerW, "")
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

	wrap := func(row string) string {
		f := tui.Fit(row, innerW)
		if border {
			return bStart + chars.Vertical + bEnd + f + bStart + chars.Vertical + bEnd
		}
		return f
	}

	if j.parseErr != "" {
		lines = append(lines, wrap("JSON parse error: "+j.parseErr))
		for r := 1; r < bh; r++ {
			lines = append(lines, wrap(""))
		}
	} else {
		for r := 0; r < bh; r++ {
			idx := j.scrollOff + r
			if idx >= len(j.rows) {
				lines = append(lines, wrap(""))
				continue
			}
			row := j.rows[idx]
			indent := strings.Repeat(" ", row.depth*j.options.IndentSize)
			var body string
			keyPart := ""
			if row.key != "" {
				if caps > 0 {
					keyPart = tui.SetForegroundColor(colors.Primary) + row.key + tui.Reset() + ": "
				} else {
					keyPart = row.key + ": "
				}
			}
			if row.isContainer {
				marker := "▸ "
				if j.expanded[row.path] {
					marker = "▾ "
				}
				if !uni {
					if j.expanded[row.path] {
						marker = "v "
					} else {
						marker = "> "
					}
				}
				summary := fmt.Sprintf("{%d}", row.childCount)
				if row.isArray {
					summary = fmt.Sprintf("[%d]", row.childCount)
				}
				body = indent + marker + keyPart + summary
			} else {
				body = indent + "  " + keyPart + j.formatPrimitive(row.value, caps, colors)
			}
			fitted := tui.Fit(body, innerW)
			if idx == j.cursor && j.Focused() {
				if caps > 0 {
					fitted = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + tui.StripANSI(fitted) + tui.Reset()
				} else {
					fitted = tui.Reverse() + tui.StripANSI(fitted) + tui.Reset()
				}
			}
			lines = append(lines, wrap(fitted))
		}
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}
	return tui.FitFrame(lines, w, h)
}
