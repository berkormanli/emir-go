package tui

import (
	"math"
	"strconv"
	"strings"
)

// GridItem configures a child component inside a Grid container.
type GridItem struct {
	Component   Component
	Column      int // 0-based; -1 for auto-placement
	Row         int // 0-based; -1 for auto-placement
	ColumnSpan  int
	RowSpan     int
	AlignSelf   Alignment
	JustifySelf Alignment
}

// GridOptions configures a Grid container.
type GridOptions struct {
	BoxOptions
	// Columns/Rows accept values like "1fr 2fr", "20 50% 1fr", or leave empty
	// and set ColumnCount/RowCount for equal fractional tracks.
	Columns     string
	Rows        string
	ColumnCount int
	RowCount    int
	Gap         int
	RowGap      int
	ColumnGap   int
	AlignItems  Alignment
	JustifyItems Alignment
}

// Grid arranges children in CSS Grid-like rows and columns supporting fixed
// cell widths, percentages, and fractional (`fr`) tracks.
type Grid struct {
	*Box
	gridOptions GridOptions
	items       []GridItem
}

// AutoGridItem creates a GridItem configured for automatic row-major placement.
func AutoGridItem(c Component) GridItem {
	return GridItem{Component: c, Column: -1, Row: -1, ColumnSpan: 1, RowSpan: 1}
}

// NewGrid creates a Grid container.
func NewGrid(id string, opts ...GridOptions) *Grid {
	var cfg GridOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.AlignItems == "" {
		cfg.AlignItems = AlignStretch
	}
	if cfg.JustifyItems == "" {
		cfg.JustifyItems = AlignStretch
	}
	if cfg.Columns == "" && cfg.ColumnCount <= 0 {
		cfg.ColumnCount = 1
	}
	if cfg.Rows == "" && cfg.RowCount <= 0 {
		cfg.RowCount = 1
	}
	g := &Grid{
		Box:         NewBox(id, cfg.BoxOptions),
		gridOptions: cfg,
	}
	g.layoutFn = g.UpdateLayout
	return g
}

// AddGridItem adds a child to the grid and updates layout.
func (g *Grid) AddGridItem(item GridItem) {
	if item.Component == nil {
		return
	}
	if item.ColumnSpan <= 0 {
		item.ColumnSpan = 1
	}
	if item.RowSpan <= 0 {
		item.RowSpan = 1
	}
	g.items = append(g.items, item)
	g.children = append(g.children, item.Component)
	g.runLayout()
	g.MarkDirty()
}

// RemoveGridItem removes the child matching id.
func (g *Grid) RemoveGridItem(id string) bool {
	for i, item := range g.items {
		if item.Component.ID() == id {
			g.items = append(g.items[:i], g.items[i+1:]...)
			return g.RemoveChild(id)
		}
	}
	return false
}

// GridItems returns a copy of the registered grid items.
func (g *Grid) GridItems() []GridItem {
	out := make([]GridItem, len(g.items))
	copy(out, g.items)
	return out
}

func resolveGridTracks(template string, count, available, gap int) []int {
	var tokens []string
	if strings.TrimSpace(template) != "" {
		tokens = strings.Fields(template)
	} else {
		if count <= 0 {
			count = 1
		}
		tokens = make([]string, count)
		for i := range tokens {
			tokens[i] = "1fr"
		}
	}

	n := len(tokens)
	totalGap := gap * max(0, n-1)
	usable := max(0, available-totalGap)

	sizes := make([]int, n)
	fr := make([]float64, n)
	totalFr := 0.0
	fixed := 0

	for i, tok := range tokens {
		switch {
		case strings.HasSuffix(tok, "fr"):
			v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "fr"), 64)
			if err != nil || v <= 0 {
				v = 1
			}
			fr[i] = v
			totalFr += v
		case strings.HasSuffix(tok, "%"):
			pct, err := strconv.ParseFloat(strings.TrimSuffix(tok, "%"), 64)
			if err != nil || pct < 0 {
				pct = 0
			}
			sz := int(math.Floor(float64(usable) * pct / 100.0))
			sizes[i] = sz
			fixed += sz
		default:
			v, err := strconv.Atoi(strings.TrimSuffix(tok, "px"))
			if err != nil || v < 0 {
				v = 0
			}
			sizes[i] = v
			fixed += v
		}
	}

	rem := max(0, usable-fixed)
	if totalFr > 0 {
		used := 0
		lastFr := -1
		for i, weight := range fr {
			if weight > 0 {
				sz := int(math.Floor(float64(rem) * weight / totalFr))
				sizes[i] = sz
				used += sz
				lastFr = i
			}
		}
		if left := rem - used; left > 0 && lastFr >= 0 {
			sizes[lastFr] += left
		}
	}

	return sizes
}

// UpdateLayout computes track sizes and positions all grid items.
func (g *Grid) UpdateLayout() {
	if len(g.items) == 0 {
		return
	}

	cs := g.computeContentArea()
	bi := g.borderInset()
	p := g.options.Padding
	originX := bi + p.Left
	originY := bi + p.Top

	colGap := g.gridOptions.Gap
	if g.gridOptions.ColumnGap > 0 {
		colGap = g.gridOptions.ColumnGap
	}
	rowGap := g.gridOptions.Gap
	if g.gridOptions.RowGap > 0 {
		rowGap = g.gridOptions.RowGap
	}

	colSizes := resolveGridTracks(g.gridOptions.Columns, g.gridOptions.ColumnCount, cs.Width, colGap)
	rowSizes := resolveGridTracks(g.gridOptions.Rows, g.gridOptions.RowCount, cs.Height, rowGap)
	numCols := len(colSizes)
	numRows := len(rowSizes)

	colOffsets := make([]int, numCols)
	acc := 0
	for i, w := range colSizes {
		colOffsets[i] = acc
		acc += w + colGap
	}
	rowOffsets := make([]int, numRows)
	acc = 0
	for i, h := range rowSizes {
		rowOffsets[i] = acc
		acc += h + rowGap
	}

	for idx, it := range g.items {
		col := it.Column
		row := it.Row
		if col < 0 || row < 0 {
			col = idx % numCols
			row = idx / numCols
		}
		if col >= numCols {
			col = numCols - 1
		}
		if row >= numRows {
			row = numRows - 1
		}
		endCol := min(numCols, col+max(1, it.ColumnSpan))
		endRow := min(numRows, row+max(1, it.RowSpan))

		cellX := colOffsets[col]
		cellY := rowOffsets[row]
		cellW := 0
		for c := col; c < endCol; c++ {
			cellW += colSizes[c]
			if c > col {
				cellW += colGap
			}
		}
		cellH := 0
		for r := row; r < endRow; r++ {
			cellH += rowSizes[r]
			if r > row {
				cellH += rowGap
			}
		}

		justify := g.gridOptions.JustifyItems
		if it.JustifySelf != "" {
			justify = it.JustifySelf
		}
		align := g.gridOptions.AlignItems
		if it.AlignSelf != "" {
			align = it.AlignSelf
		}

		nat := it.Component.Size()
		w, h := nat.Width, nat.Height
		x, y := cellX, cellY

		switch justify {
		case AlignStretch:
			w = cellW
		case AlignCenter:
			x += max(0, (cellW-w)/2)
		case AlignEnd:
			x += max(0, cellW-w)
		}
		switch align {
		case AlignStretch:
			h = cellH
		case AlignCenter:
			y += max(0, (cellH-h)/2)
		case AlignEnd:
			y += max(0, cellH-h)
		}

		it.Component.SetSize(Size{Width: w, Height: h})
		it.Component.SetPosition(Position{X: originX + x, Y: originY + y})
	}
}
