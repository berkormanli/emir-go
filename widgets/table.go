package widgets

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// SortDirection specifies ascending or descending sort order.
type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

// TableColumn defines a column in a Table widget.
type TableColumn struct {
	Key      string
	Header   string
	Width    int
	Align    tui.TextAlign
	Format   func(val any, row map[string]any) string
	Sortable *bool
}

// TableOptions configures Table appearance and interactivity.
type TableOptions struct {
	ShowBorder     *bool
	BorderStyle    tui.BorderType
	ShowHeader     *bool
	ShowRowNumbers bool
	Selectable     bool
	MultiSelect    bool
	Sortable       *bool
	Padding        int
	Ellipsis       string
}

// Table renders structured tabular data with sorting, row selection, scrolling,
// and exact cell dimensions.
type Table struct {
	tui.BaseComponent
	columns       []TableColumn
	rawRows       []map[string]any
	viewRows      []map[string]any
	options       TableOptions
	focusedRow    int
	scrollTop     int
	selected      map[int]bool
	sortColumn    string
	sortDirection SortDirection
	theme         *tui.ThemeManager

	onSelect func(row map[string]any, index int)
	onSort   func(col string, dir SortDirection)
}

// NewTable creates a Table component with columns and initial rows.
func NewTable(id string, columns []TableColumn, rows []map[string]any, opts ...TableOptions) *Table {
	var cfg TableOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderSingle
	}
	if cfg.Ellipsis == "" {
		cfg.Ellipsis = "…"
	}
	t := &Table{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 12}),
		columns:       slices.Clone(columns),
		rawRows:       slices.Clone(rows),
		options:       cfg,
		selected:      make(map[int]bool),
		sortDirection: SortAsc,
		theme:         tui.DefaultThemeManager(),
	}
	t.rebuildView()
	return t
}

// SetOnSelect registers a callback fired when Enter is pressed on a row.
func (t *Table) SetOnSelect(fn func(row map[string]any, index int)) { t.onSelect = fn }

// SetOnSort registers a callback fired when the sort column/direction changes.
func (t *Table) SetOnSort(fn func(col string, dir SortDirection)) { t.onSort = fn }

// SetRows replaces all table rows and clears selection.
func (t *Table) SetRows(rows []map[string]any) {
	t.rawRows = slices.Clone(rows)
	t.selected = make(map[int]bool)
	t.focusedRow = 0
	t.scrollTop = 0
	t.rebuildView()
	t.MarkDirty()
}

// Rows returns the rows in their current display/sorted order.
func (t *Table) Rows() []map[string]any { return slices.Clone(t.viewRows) }

// FocusedRow returns the index of the cursor row.
func (t *Table) FocusedRow() int { return t.focusedRow }

// SelectedRows returns the sorted indices of selected rows.
func (t *Table) SelectedRows() []int {
	out := make([]int, 0, len(t.selected))
	for idx, ok := range t.selected {
		if ok && idx >= 0 && idx < len(t.viewRows) {
			out = append(out, idx)
		}
	}
	sort.Ints(out)
	return out
}

// SelectedData returns the row maps corresponding to SelectedRows.
func (t *Table) SelectedData() []map[string]any {
	indices := t.SelectedRows()
	out := make([]map[string]any, 0, len(indices))
	for _, idx := range indices {
		out = append(out, t.viewRows[idx])
	}
	return out
}

// SortBy sorts the table by key in dir order.
func (t *Table) SortBy(key string, dir SortDirection) {
	t.sortColumn = key
	if dir != SortDesc {
		dir = SortAsc
	}
	t.sortDirection = dir
	t.rebuildView()
	if t.onSort != nil {
		t.onSort(key, dir)
	}
	t.MarkDirty()
}

// ToggleSort cycles sorting on the next sortable column (or toggles direction
// if already sorting by that column).
func (t *Table) ToggleSort(key string) {
	if t.sortColumn == key {
		if t.sortDirection == SortAsc {
			t.SortBy(key, SortDesc)
		} else {
			t.SortBy(key, SortAsc)
		}
		return
	}
	t.SortBy(key, SortAsc)
}

func (t *Table) rebuildView() {
	t.viewRows = slices.Clone(t.rawRows)
	if t.sortColumn == "" {
		return
	}
	key := t.sortColumn
	desc := t.sortDirection == SortDesc
	sort.SliceStable(t.viewRows, func(i, j int) bool {
		cmp := compareValues(t.viewRows[i][key], t.viewRows[j][key])
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})
}

func compareValues(a, b any) int {
	fa, okA := toFloat(a)
	fb, okB := toFloat(b)
	if okA && okB {
		switch {
		case fa < fb:
			return -1
		case fa > fb:
			return 1
		default:
			return 0
		}
	}
	sa := fmt.Sprint(a)
	sb := fmt.Sprint(b)
	if a == nil {
		sa = ""
	}
	if b == nil {
		sb = ""
	}
	return strings.Compare(strings.ToLower(sa), strings.ToLower(sb))
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func (t *Table) hasBorder() bool {
	return boolOpt(t.options.ShowBorder, true) && t.options.BorderStyle != tui.BorderNone
}

func (t *Table) bodyHeight() int {
	h := t.Size().Height
	if t.hasBorder() {
		h -= 2
	}
	if boolOpt(t.options.ShowHeader, true) {
		h -= 2 // header + separator
	}
	return max(0, h)
}

func (t *Table) ensureVisible() {
	bh := t.bodyHeight()
	if bh <= 0 {
		return
	}
	if t.focusedRow < t.scrollTop {
		t.scrollTop = t.focusedRow
	} else if t.focusedRow >= t.scrollTop+bh {
		t.scrollTop = t.focusedRow - bh + 1
	}
	maxScroll := max(0, len(t.viewRows)-bh)
	if t.scrollTop > maxScroll {
		t.scrollTop = maxScroll
	}
	if t.scrollTop < 0 {
		t.scrollTop = 0
	}
}

func (t *Table) formatCell(col TableColumn, row map[string]any) string {
	val := row[col.Key]
	if col.Format != nil {
		return col.Format(val, row)
	}
	if val == nil {
		return ""
	}
	return fmt.Sprint(val)
}

func (t *Table) columnWidths(avail int) []int {
	n := len(t.columns)
	if n == 0 {
		return nil
	}
	sepW := max(0, n-1)
	if t.options.ShowRowNumbers {
		avail -= 4
	}
	usable := max(n, avail-sepW)
	widths := make([]int, n)
	fixed := 0
	autoCount := 0
	for i, col := range t.columns {
		if col.Width > 0 {
			widths[i] = col.Width
			fixed += col.Width
		} else {
			w := tui.VisibleLength(col.Header) + 2
			for _, row := range t.viewRows {
				if cw := tui.VisibleLength(t.formatCell(col, row)) + t.options.Padding*2; cw > w {
					w = cw
				}
			}
			widths[i] = max(3, min(w, 40))
			autoCount++
		}
	}
	total := 0
	for _, w := range widths {
		total += w
	}
	if total > usable {
		// Shrink widest columns proportionally until fitting.
		for total > usable {
			maxIdx := -1
			for i, w := range widths {
				if w > 3 && (maxIdx == -1 || w > widths[maxIdx]) {
					maxIdx = i
				}
			}
			if maxIdx == -1 {
				break
			}
			widths[maxIdx]--
			total--
		}
	} else if total < usable && autoCount > 0 {
		extra := usable - total
		for i, col := range t.columns {
			if col.Width <= 0 && extra > 0 {
				add := extra / autoCount
				if add == 0 {
					add = 1
				}
				widths[i] += add
				extra -= add
				autoCount--
			}
		}
	}
	_ = fixed
	return widths
}

// HandleInput processes keyboard navigation, selection, sorting, and mouse scroll.
func (t *Table) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil {
		bh := t.bodyHeight()
		if ev.Mouse.Action == tui.MouseScroll {
			if ev.Mouse.Button == tui.MouseWheelUp && t.scrollTop > 0 {
				t.scrollTop--
				t.MarkDirty()
			} else if ev.Mouse.Button == tui.MouseWheelDown && t.scrollTop < max(0, len(t.viewRows)-bh) {
				t.scrollTop++
				t.MarkDirty()
			}
			return true
		}
		if ev.Mouse.Action == tui.MousePress && ev.Mouse.Button == tui.MouseLeft {
			relY := ev.Mouse.Y - t.Position().Y
			if t.hasBorder() {
				relY--
			}
			if boolOpt(t.options.ShowHeader, true) {
				relY -= 2
			}
			idx := t.scrollTop + relY
			if idx >= 0 && idx < len(t.viewRows) {
				t.focusedRow = idx
				if t.options.Selectable {
					t.toggleSelect(idx)
				}
				t.MarkDirty()
				return true
			}
		}
		return false
	}

	if ev.Type != tui.EventKey || len(t.viewRows) == 0 {
		return false
	}

	bh := max(1, t.bodyHeight())
	switch ev.Key {
	case "up", "k":
		if t.focusedRow > 0 {
			t.focusedRow--
			t.ensureVisible()
			t.MarkDirty()
		}
		return true
	case "down", "j":
		if t.focusedRow < len(t.viewRows)-1 {
			t.focusedRow++
			t.ensureVisible()
			t.MarkDirty()
		}
		return true
	case "pageup":
		t.focusedRow = max(0, t.focusedRow-bh)
		t.ensureVisible()
		t.MarkDirty()
		return true
	case "pagedown":
		t.focusedRow = min(len(t.viewRows)-1, t.focusedRow+bh)
		t.ensureVisible()
		t.MarkDirty()
		return true
	case "home":
		t.focusedRow = 0
		t.ensureVisible()
		t.MarkDirty()
		return true
	case "end":
		t.focusedRow = len(t.viewRows) - 1
		t.ensureVisible()
		t.MarkDirty()
		return true
	case "space", " ":
		if t.options.Selectable || t.options.MultiSelect {
			t.toggleSelect(t.focusedRow)
			t.MarkDirty()
			return true
		}
	case "enter":
		if t.onSelect != nil && t.focusedRow >= 0 && t.focusedRow < len(t.viewRows) {
			t.onSelect(t.viewRows[t.focusedRow], t.focusedRow)
			return true
		}
	case "s":
		if boolOpt(t.options.Sortable, true) && len(t.columns) > 0 {
			nextIdx := 0
			for i, col := range t.columns {
				if col.Key == t.sortColumn {
					nextIdx = (i + 1) % len(t.columns)
					break
				}
			}
			for step := 0; step < len(t.columns); step++ {
				col := t.columns[(nextIdx+step)%len(t.columns)]
				if boolOpt(col.Sortable, true) {
					t.SortBy(col.Key, SortAsc)
					return true
				}
			}
		}
	}
	return false
}

func (t *Table) toggleSelect(idx int) {
	if !t.options.MultiSelect {
		was := t.selected[idx]
		t.selected = make(map[int]bool)
		if !was {
			t.selected[idx] = true
		}
		return
	}
	if t.selected[idx] {
		delete(t.selected, idx)
	} else {
		t.selected[idx] = true
	}
}

func alignCell(text string, width int, align tui.TextAlign, ellipsis string) string {
	trunc := tui.Truncate(text, width, ellipsis)
	l := tui.VisibleLength(trunc)
	if l >= width {
		return trunc
	}
	gap := width - l
	switch align {
	case tui.TextAlignRight:
		return strings.Repeat(" ", gap) + trunc
	case tui.TextAlignCenter:
		left := gap / 2
		return strings.Repeat(" ", left) + trunc + strings.Repeat(" ", gap-left)
	default:
		return trunc + strings.Repeat(" ", gap)
	}
}

// Render returns an exact Size().Width × Size().Height frame.
func (t *Table) Render() string {
	defer t.MarkClean()
	sz := t.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	t.ensureVisible()
	caps := t.theme.ColorCapabilities()
	colors := t.theme.CurrentTheme().Colors
	unicode := t.theme.UnicodeEnabled()
	border := t.hasBorder() && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}
	colSep := "│"
	hChar := "─"
	if !unicode {
		colSep = "|"
		hChar = "-"
	}
	widths := t.columnWidths(innerW)
	bh := t.bodyHeight()

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	if border {
		chars = mBorder(t.theme, t.options.BorderStyle)
		if caps > 0 {
			col := colors.Border
			if t.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		lines = append(lines, bStart+chars.TopLeft+strings.Repeat(chars.Horizontal, innerW)+chars.TopRight+bEnd)
	}

	wrapBorder := func(inner string) string {
		fitted := tui.Fit(inner, innerW)
		if border {
			return bStart + chars.Vertical + bEnd + fitted + bStart + chars.Vertical + bEnd
		}
		return fitted
	}

	if boolOpt(t.options.ShowHeader, true) {
		var hdr []string
		if t.options.ShowRowNumbers {
			hdr = append(hdr, " # ")
		}
		for i, col := range t.columns {
			label := col.Header
			if col.Key == t.sortColumn {
				arrow := " ▲"
				if t.sortDirection == SortDesc {
					arrow = " ▼"
				}
				if !unicode {
					arrow = " ^"
					if t.sortDirection == SortDesc {
						arrow = " v"
					}
				}
				label += arrow
			}
			hdr = append(hdr, alignCell(label, widths[i], col.Align, t.options.Ellipsis))
		}
		headerLine := strings.Join(hdr, colSep)
		if caps > 0 {
			headerLine = tui.Bold() + tui.SetForegroundColor(colors.Primary) + tui.Fit(headerLine, innerW) + tui.Reset()
		} else {
			headerLine = tui.Bold() + tui.Fit(headerLine, innerW) + tui.Reset()
		}
		lines = append(lines, wrapBorder(headerLine))
		lines = append(lines, wrapBorder(strings.Repeat(hChar, innerW)))
	}

	for r := 0; r < bh; r++ {
		idx := t.scrollTop + r
		if idx >= len(t.viewRows) {
			lines = append(lines, wrapBorder(""))
			continue
		}
		row := t.viewRows[idx]
		var cells []string
		if t.options.ShowRowNumbers {
			cells = append(cells, fmt.Sprintf("%2d ", idx+1))
		}
		for i, col := range t.columns {
			cells = append(cells, alignCell(t.formatCell(col, row), widths[i], col.Align, t.options.Ellipsis))
		}
		rowLine := tui.Fit(strings.Join(cells, colSep), innerW)
		if idx == t.focusedRow && t.Focused() {
			if caps > 0 {
				rowLine = tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + rowLine + tui.Reset()
			} else {
				rowLine = tui.Reverse() + rowLine + tui.Reset()
			}
		} else if t.selected[idx] {
			if caps > 0 {
				rowLine = tui.Bold() + tui.SetForegroundColor(colors.Success) + rowLine + tui.Reset()
			} else {
				rowLine = tui.Bold() + rowLine + tui.Reset()
			}
		}
		lines = append(lines, wrapBorder(rowLine))
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}

	return tui.FitFrame(lines, w, h)
}

func mBorder(tm *tui.ThemeManager, bt tui.BorderType) tui.BorderChars {
	return tm.EffectiveBorderChars(bt)
}
