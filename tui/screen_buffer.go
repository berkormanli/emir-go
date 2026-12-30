package tui

import (
	"strings"

	"github.com/rivo/uniseg"
)

// Cell represents one terminal cell: its grapheme string and active SGR style
// prefix. A wide character occupies its cell plus a continuation cell whose
// Char is "".
type Cell struct {
	Char  string
	Style string
}

// DiffStats summarizes the work performed by the most recent ScreenBuffer.Diff.
type DiffStats struct {
	ChangedCells int
	Runs         int
	Bytes        int
}

// ScreenBuffer is a double-buffered off-screen grid of styled cells.
// Write draws text into the back buffer, and Diff compares it against the
// previous frame to emit minimal ANSI cursor moves and cell updates.
type ScreenBuffer struct {
	width       int
	height      int
	front       [][]Cell
	back        [][]Cell
	hasPrevious bool
	lastStats   DiffStats
}

// NewScreenBuffer allocates a ScreenBuffer of the given dimensions.
func NewScreenBuffer(width, height int) *ScreenBuffer {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	return &ScreenBuffer{
		width:  width,
		height: height,
		front:  allocateGrid(width, height),
		back:   allocateGrid(width, height),
	}
}

func allocateGrid(width, height int) [][]Cell {
	grid := make([][]Cell, height)
	for y := 0; y < height; y++ {
		row := make([]Cell, width)
		for x := 0; x < width; x++ {
			row[x] = Cell{Char: " "}
		}
		grid[y] = row
	}
	return grid
}

func (sb *ScreenBuffer) Width() int          { return sb.width }
func (sb *ScreenBuffer) Height() int         { return sb.height }
func (sb *ScreenBuffer) LastStats() DiffStats { return sb.lastStats }

// Resize changes the buffer size and invalidates the previous frame.
func (sb *ScreenBuffer) Resize(width, height int) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	if width == sb.width && height == sb.height {
		return
	}
	sb.width = width
	sb.height = height
	sb.front = allocateGrid(width, height)
	sb.back = allocateGrid(width, height)
	sb.hasPrevious = false
}

// Clear blanks the back buffer while preserving the previous frame for diffing.
func (sb *ScreenBuffer) Clear() {
	for y := 0; y < sb.height; y++ {
		row := sb.back[y]
		for x := 0; x < sb.width; x++ {
			row[x].Char = " "
			row[x].Style = ""
		}
	}
}

// Invalidate forgets the previous frame so the next Diff redraws every cell.
func (sb *ScreenBuffer) Invalidate() {
	sb.hasPrevious = false
}

// Write draws text at a 0-based coordinate. '\n' advances to the next row at
// the same starting column. Output outside the buffer or optional clip rect is
// discarded.
func (sb *ScreenBuffer) Write(x, y int, text string, clip *Rect) {
	minX, minY := 0, 0
	maxX, maxY := sb.width, sb.height
	if clip != nil {
		if clip.X > minX {
			minX = clip.X
		}
		if clip.Y > minY {
			minY = clip.Y
		}
		if clip.X+clip.Width < maxX {
			maxX = clip.X + clip.Width
		}
		if clip.Y+clip.Height < maxY {
			maxY = clip.Y + clip.Height
		}
	}

	col := x
	row := y
	style := ""
	i := 0

	for i < len(text) {
		if text[i] == '\x1b' {
			end := i + 64
			if end > len(text) {
				end = len(text)
			}
			rest := text[i:end]
			if m := sgrPrefixPattern.FindStringSubmatch(rest); m != nil {
				params := m[1]
				if params == "" || params == "0" {
					style = ""
				} else {
					style += m[0]
				}
				i += len(m[0])
				continue
			}
			if loc := ansiPrefixPattern.FindStringIndex(rest); loc != nil {
				i += loc[1]
			} else {
				i++
			}
			continue
		}

		if text[i] == '\n' {
			row++
			col = x
			i++
			continue
		}
		if text[i] == '\r' {
			col = x
			i++
			continue
		}

		// Collect printable chunk until next ESC, \n, or \r.
		j := i
		for j < len(text) && text[j] != '\x1b' && text[j] != '\n' && text[j] != '\r' {
			j++
		}
		chunk := text[i:j]
		i = j

		g := uniseg.NewGraphemes(chunk)
		for g.Next() {
			ch := g.Str()
			w := g.Width()
			if w == 0 {
				if row >= minY && row < maxY && col-1 >= minX && col-1 < maxX {
					sb.back[row][col-1].Char += ch
				}
				continue
			}
			if row >= minY && row < maxY {
				if col >= minX && col+w-1 < maxX {
					sb.back[row][col].Char = ch
					sb.back[row][col].Style = style
					if w == 2 {
						sb.back[row][col+1].Char = ""
						sb.back[row][col+1].Style = style
					}
				}
			}
			col += w
		}
	}
}

// Fill fills a rectangle of the back buffer with ch and style.
func (sb *ScreenBuffer) Fill(x, y, width, height int, ch, style string) {
	x0 := max(0, x)
	y0 := max(0, y)
	x1 := min(sb.width, x+width)
	y1 := min(sb.height, y+height)
	for row := y0; row < y1; row++ {
		for col := x0; col < x1; col++ {
			sb.back[row][col].Char = ch
			sb.back[row][col].Style = style
		}
	}
}

// CellAt returns the cell at (x, y) in the back buffer and whether it is in bounds.
func (sb *ScreenBuffer) CellAt(x, y int) (Cell, bool) {
	if y < 0 || y >= sb.height || x < 0 || x >= sb.width {
		return Cell{}, false
	}
	return sb.back[y][x], true
}

// Lines returns the back buffer as plain text lines without ANSI styles.
func (sb *ScreenBuffer) Lines() []string {
	lines := make([]string, sb.height)
	var b strings.Builder
	for y, row := range sb.back {
		b.Reset()
		for _, cell := range row {
			b.WriteString(cell.Char)
		}
		lines[y] = b.String()
	}
	return lines
}

// StyledLines returns the back buffer as ANSI-styled lines, each exactly width
// visible columns wide.
func (sb *ScreenBuffer) StyledLines() []string {
	lines := make([]string, sb.height)
	var b strings.Builder
	for y, row := range sb.back {
		b.Reset()
		current := ""
		for _, cell := range row {
			if cell.Char == "" {
				continue
			}
			if cell.Style != current {
				if current != "" {
					b.WriteString(Reset())
				}
				b.WriteString(cell.Style)
				current = cell.Style
			}
			b.WriteString(cell.Char)
		}
		if current != "" {
			b.WriteString(Reset())
		}
		lines[y] = b.String()
	}
	return lines
}

// Diff compares the back buffer against the previous frame and returns minimal
// ANSI terminal output (1-based cursor moves) to synchronize the screen.
// Afterward, the back buffer becomes the previous frame.
func (sb *ScreenBuffer) Diff() string {
	var out strings.Builder
	changedCells := 0
	runs := 0

	for y := 0; y < sb.height; y++ {
		next := sb.back[y]
		prev := sb.front[y]
		x := 0
		for x < sb.width {
			if sb.hasPrevious && next[x] == prev[x] {
				x++
				continue
			}

			// Start run one cell earlier if landing on a wide-char continuation.
			start := x
			if next[start].Char == "" && start > 0 {
				start--
			}
			out.WriteString(MoveCursor(start+1, y+1))
			runs++

			hasStyle := false
			currentStyle := ""
			end := start
			for end < sb.width {
				cell := next[end]
				unchanged := sb.hasPrevious && cell == prev[end]
				// Never split a wide character across runs.
				if unchanged && end > x && cell.Char != "" {
					break
				}
				if !hasStyle || cell.Style != currentStyle {
					out.WriteString(Reset())
					out.WriteString(cell.Style)
					currentStyle = cell.Style
					hasStyle = true
				}
				out.WriteString(cell.Char)
				changedCells++
				end++
			}
			x = end
		}
	}

	if out.Len() > 0 {
		out.WriteString(Reset())
	}

	result := out.String()
	sb.lastStats = DiffStats{
		ChangedCells: changedCells,
		Runs:         runs,
		Bytes:        len(result),
	}

	// Swap front and back buffers.
	sb.front, sb.back = sb.back, sb.front
	sb.hasPrevious = true
	return result
}
