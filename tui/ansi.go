package tui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/rivo/uniseg"
)

// ANSI escape sequence generators.
func MoveCursor(x, y int) string         { return fmt.Sprintf("\x1b[%d;%dH", y, x) }
func MoveCursorUp(lines int) string      { return fmt.Sprintf("\x1b[%dA", lines) }
func MoveCursorDown(lines int) string    { return fmt.Sprintf("\x1b[%dB", lines) }
func MoveCursorRight(cols int) string    { return fmt.Sprintf("\x1b[%dC", cols) }
func MoveCursorLeft(cols int) string     { return fmt.Sprintf("\x1b[%dD", cols) }
func SaveCursorPosition() string         { return "\x1b[s" }
func RestoreCursorPosition() string      { return "\x1b[u" }
func HideCursor() string                 { return "\x1b[?25l" }
func ShowCursor() string                 { return "\x1b[?25h" }
func ClearScreen() string                { return "\x1b[2J" }
func ClearLine() string                  { return "\x1b[2K" }
func ClearLineFromCursor() string        { return "\x1b[0K" }
func ClearLineToCursor() string          { return "\x1b[1K" }
func ClearScreenFromCursor() string      { return "\x1b[0J" }
func ClearScreenToCursor() string        { return "\x1b[1J" }
func EnterAlternateScreen() string       { return "\x1b[?1049h" }
func ExitAlternateScreen() string        { return "\x1b[?1049l" }
func EnableBracketedPaste() string       { return "\x1b[?2004h" }
func DisableBracketedPaste() string      { return "\x1b[?2004l" }
func Reset() string                      { return "\x1b[0m" }
func Bold() string                       { return "\x1b[1m" }
func Dim() string                        { return "\x1b[2m" }
func Italic() string                     { return "\x1b[3m" }
func Underline() string                  { return "\x1b[4m" }
func Blink() string                      { return "\x1b[5m" }
func Reverse() string                    { return "\x1b[7m" }
func Strikethrough() string              { return "\x1b[9m" }
func WriteAt(x, y int, s string) string  { return MoveCursor(x, y) + s }

// EnableMouse enables SGR extended mouse reporting (clicks, drags, and
// optionally motion).
func EnableMouse(trackMotion bool) string {
	s := "\x1b[?1000h\x1b[?1002h"
	if trackMotion {
		s += "\x1b[?1003h"
	}
	return s + "\x1b[?1006h"
}

// DisableMouse disables all mouse reporting modes enabled by EnableMouse.
func DisableMouse() string {
	return "\x1b[?1006l\x1b[?1003l\x1b[?1002l\x1b[?1000l"
}

// SetForegroundColor emits a 16-color ANSI foreground code (0-15).
func SetForegroundColor(color int) string {
	switch {
	case color >= 0 && color <= 7:
		return fmt.Sprintf("\x1b[3%dm", color)
	case color >= 8 && color <= 15:
		return fmt.Sprintf("\x1b[9%dm", color-8)
	default:
		return ""
	}
}

// SetBackgroundColor emits a 16-color ANSI background code (0-15).
func SetBackgroundColor(color int) string {
	switch {
	case color >= 0 && color <= 7:
		return fmt.Sprintf("\x1b[4%dm", color)
	case color >= 8 && color <= 15:
		return fmt.Sprintf("\x1b[10%dm", color-8)
	default:
		return ""
	}
}

// SetForegroundColor256 emits a 256-color ANSI foreground code.
func SetForegroundColor256(color int) string {
	if color >= 0 && color <= 255 {
		return fmt.Sprintf("\x1b[38;5;%dm", color)
	}
	return ""
}

// SetBackgroundColor256 emits a 256-color ANSI background code.
func SetBackgroundColor256(color int) string {
	if color >= 0 && color <= 255 {
		return fmt.Sprintf("\x1b[48;5;%dm", color)
	}
	return ""
}

// SetForegroundColorRGB emits a 24-bit truecolor foreground code.
func SetForegroundColorRGB(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

// SetBackgroundColorRGB emits a 24-bit truecolor background code.
func SetBackgroundColorRGB(r, g, b int) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b)
}

// ansiPattern matches CSI sequences, OSC sequences, and 2-byte escapes.
var ansiPattern = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[@-Z\\-_]`)

// sgrPrefixPattern matches an SGR sequence at the start of a string.
var sgrPrefixPattern = regexp.MustCompile(`^\x1b\[([0-9;]*)m`)

// ansiPrefixPattern matches any ANSI sequence at the start of a string.
var ansiPrefixPattern = regexp.MustCompile(`^(?:` + ansiPattern.String() + `)`)

// StripANSI removes all ANSI escape sequences from text.
func StripANSI(text string) string {
	return ansiPattern.ReplaceAllString(text, "")
}

// VisibleLength returns the visible terminal column width of text, ignoring
// ANSI escape sequences and accounting for East Asian wide characters and emoji
// grapheme clusters.
func VisibleLength(text string) int {
	return uniseg.StringWidth(StripANSI(text))
}

// Truncate truncates text to maxWidth visible columns while keeping ANSI
// sequences intact. If text is cut, ellipsis is appended (counted within
// maxWidth) and an ANSI reset is emitted if any escape sequence was seen.
func Truncate(text string, maxWidth int, ellipsis string) string {
	if maxWidth <= 0 {
		return ""
	}
	if VisibleLength(text) <= maxWidth {
		return text
	}

	ellipsisWidth := VisibleLength(ellipsis)
	target := maxWidth - ellipsisWidth
	if target < 0 {
		target = 0
	}

	var out strings.Builder
	width := 0
	hasANSI := false
	i := 0
	for i < len(text) {
		if text[i] == '\x1b' {
			if loc := ansiPrefixPattern.FindStringIndex(text[i:]); loc != nil {
				out.WriteString(text[i : i+loc[1]])
				hasANSI = true
				i += loc[1]
				continue
			}
		}

		// Find next ESC so we can segment printable text as grapheme clusters.
		nextEsc := strings.IndexByte(text[i:], '\x1b')
		var chunk string
		if nextEsc == -1 {
			chunk = text[i:]
			i = len(text)
		} else {
			chunk = text[i : i+nextEsc]
			i += nextEsc
		}

		g := uniseg.NewGraphemes(chunk)
		stopped := false
		for g.Next() {
			cw := g.Width()
			if width+cw > target {
				stopped = true
				break
			}
			out.WriteString(g.Str())
			width += cw
		}
		if stopped {
			break
		}
	}

	out.WriteString(ellipsis)
	if hasANSI {
		out.WriteString(Reset())
	}
	return out.String()
}

// PadEnd pads text on the right with spaces to width visible columns.
func PadEnd(text string, width int) string {
	l := VisibleLength(text)
	if l >= width {
		return text
	}
	return text + strings.Repeat(" ", width-l)
}

// PadStart pads text on the left with spaces to width visible columns.
func PadStart(text string, width int) string {
	l := VisibleLength(text)
	if l >= width {
		return text
	}
	return strings.Repeat(" ", width-l) + text
}

// Fit truncates or pads text so it is exactly width visible columns.
func Fit(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return PadEnd(Truncate(text, width, ""), width)
}

// SliceVisible slices text by visible terminal columns [startCol, startCol+width),
// preserving ANSI SGR escape sequences and handling wide graphemes cleanly.
func SliceVisible(text string, startCol, width int) string {
	if width <= 0 {
		return ""
	}
	if startCol <= 0 {
		return Truncate(text, width, "")
	}

	endCol := startCol + width
	col := 0
	activeSGR := ""
	started := false
	var out strings.Builder
	i := 0

	for i < len(text) && col < endCol {
		if text[i] == '\x1b' {
			if loc := ansiPrefixPattern.FindStringIndex(text[i:]); loc != nil {
				seq := text[i : i+loc[1]]
				if started {
					out.WriteString(seq)
				} else if m := sgrPrefixPattern.FindStringSubmatch(seq); m != nil {
					if m[1] == "" || m[1] == "0" {
						activeSGR = ""
					} else {
						activeSGR += seq
					}
				}
				i += loc[1]
				continue
			}
		}

		nextEsc := strings.IndexByte(text[i:], '\x1b')
		var chunk string
		if nextEsc == -1 {
			chunk = text[i:]
			i = len(text)
		} else {
			chunk = text[i : i+nextEsc]
			i += nextEsc
		}

		g := uniseg.NewGraphemes(chunk)
		for g.Next() && col < endCol {
			ch := g.Str()
			cw := g.Width()
			if col+cw > startCol {
				if !started {
					started = true
					if activeSGR != "" {
						out.WriteString(activeSGR)
					}
				}
				if col < startCol && cw == 2 {
					out.WriteByte(' ')
				} else if col+cw > endCol {
					out.WriteByte(' ')
				} else {
					out.WriteString(ch)
				}
			}
			col += cw
		}
	}

	if started && activeSGR != "" {
		out.WriteString(Reset())
	}
	return out.String()
}

// FitFrame returns a string with exactly height lines, each exactly width
// visible terminal columns wide.
func FitFrame(lines []string, width, height int) string {
	if width < 0 {
		width = 0
	}
	if height <= 0 {
		return ""
	}
	out := make([]string, height)
	for i := 0; i < height; i++ {
		if i < len(lines) {
			out[i] = Fit(lines[i], width)
		} else {
			out[i] = strings.Repeat(" ", width)
		}
	}
	return strings.Join(out, "\n")
}

// WrapText word-wraps text to width columns, preserving existing newlines.
// Lines that already fit are kept unchanged; words longer than width are split.
// Always returns at least one line.
func WrapText(text string, width int) []string {
	if width <= 0 {
		return []string{""}
	}
	paragraphs := strings.Split(text, "\n")
	result := make([]string, 0, len(paragraphs))
	for _, para := range paragraphs {
		if VisibleLength(para) <= width {
			result = append(result, para)
			continue
		}
		words := strings.Fields(para)
		if len(words) == 0 {
			result = append(result, "")
			continue
		}
		line := ""
		for _, word := range words {
			rest := word
			for VisibleLength(rest) > width {
				if line != "" {
					result = append(result, line)
					line = ""
				}
				head := Truncate(rest, width, "")
				consumed := len(head)
				if !strings.HasPrefix(rest, head) {
					rst := Reset()
					if strings.HasSuffix(head, rst) {
						consumed = len(head) - len(rst)
					}
				}
				if VisibleLength(head) == 0 || consumed <= 0 || consumed > len(rest) {
					// Next grapheme is wider than width (e.g. wide char at width 1).
					break
				}
				result = append(result, head)
				rest = rest[consumed:]
			}
			if line == "" {
				line = rest
			} else if VisibleLength(line)+1+VisibleLength(rest) <= width {
				line += " " + rest
			} else {
				result = append(result, line)
				line = rest
			}
		}
		result = append(result, line)
	}
	if len(result) == 0 {
		return []string{""}
	}
	return result
}
