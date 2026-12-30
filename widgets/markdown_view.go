package widgets

import (
	"regexp"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// MarkdownViewOptions configures a MarkdownView viewer.
type MarkdownViewOptions struct {
	Markdown      string
	Title         string
	ShowBorder    bool
	BorderStyle   tui.BorderType
	ShowScrollbar *bool
	Padding       int
	ScrollStep    int
}

var (
	mdBoldRE   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdItalicRE = regexp.MustCompile(`\*([^*]+)\*`)
	mdCodeRE   = regexp.MustCompile("`([^`]+)`")
	mdLinkRE   = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	mdTblSepRE = regexp.MustCompile(`^\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?$`)
	mdListRE   = regexp.MustCompile(`^(\s*)([-*+]|\d+\.)\s+(.*)$`)
)

func isMarkdownRule(line string) bool {
	s := strings.ReplaceAll(strings.TrimSpace(line), " ", "")
	s = strings.ReplaceAll(s, "\t", "")
	if len(s) < 3 {
		return false
	}
	ch := s[0]
	if ch != '-' && ch != '*' && ch != '_' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] != ch {
			return false
		}
	}
	return true
}

// MarkdownView is a zero-dependency scrollable terminal Markdown viewer.
type MarkdownView struct {
	tui.BaseComponent
	markdown    string
	options     MarkdownViewOptions
	scrollY     int
	cachedLines []string
	cachedW     int
	cachedUni   bool
	cachedCols  int
	theme       *tui.ThemeManager
}

// NewMarkdownView creates a MarkdownView component.
func NewMarkdownView(id string, opts ...MarkdownViewOptions) *MarkdownView {
	var cfg MarkdownViewOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderRounded
	}
	if cfg.ScrollStep <= 0 {
		cfg.ScrollStep = 1
	}
	return &MarkdownView{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 70, Height: 20}),
		markdown:      cfg.Markdown,
		options:       cfg,
		cachedW:       -1,
		theme:         tui.DefaultThemeManager(),
	}
}

func (m *MarkdownView) SetMarkdown(md string) {
	if m.markdown == md {
		return
	}
	m.markdown = md
	m.cachedW = -1
	m.MarkDirty()
}

func (m *MarkdownView) Markdown() string { return m.markdown }

func (m *MarkdownView) ScrollTo(y int) {
	m.scrollY = max(0, min(m.maxScroll(), y))
	m.MarkDirty()
}
func (m *MarkdownView) ScrollBy(dy int) { m.ScrollTo(m.scrollY + dy) }
func (m *MarkdownView) ScrollToTop()    { m.ScrollTo(0) }
func (m *MarkdownView) ScrollToBottom() { m.ScrollTo(m.maxScroll()) }

func (m *MarkdownView) hasBorder() bool {
	return m.options.ShowBorder && m.options.BorderStyle != tui.BorderNone
}

func (m *MarkdownView) contentDims() (textW, viewH, barW int) {
	sz := m.Size()
	w, h := sz.Width, sz.Height
	if m.hasBorder() {
		w -= 2
		h -= 2
	}
	w = max(0, w-m.options.Padding*2)
	h = max(0, h)
	if boolOpt(m.options.ShowScrollbar, true) && w > 1 {
		barW = 1
		w--
	}
	return w, h, barW
}

func (m *MarkdownView) maxScroll() int {
	tw, vh, _ := m.contentDims()
	lines := m.layoutLines(tw)
	return max(0, len(lines)-vh)
}

func (m *MarkdownView) styleInline(s string, caps int, colors tui.ColorScheme) string {
	s = mdLinkRE.ReplaceAllStringFunc(s, func(match string) string {
		parts := mdLinkRE.FindStringSubmatch(match)
		if caps > 0 {
			return tui.Underline() + tui.SetForegroundColor(colors.Link) + parts[1] + tui.Reset() + " (" + parts[2] + ")"
		}
		return parts[1] + " (" + parts[2] + ")"
	})
	s = mdCodeRE.ReplaceAllStringFunc(s, func(match string) string {
		parts := mdCodeRE.FindStringSubmatch(match)
		if caps > 0 {
			return tui.SetForegroundColor(colors.Warning) + parts[1] + tui.Reset()
		}
		return "`" + parts[1] + "`"
	})
	s = mdBoldRE.ReplaceAllStringFunc(s, func(match string) string {
		parts := mdBoldRE.FindStringSubmatch(match)
		return tui.Bold() + parts[1] + tui.Reset()
	})
	s = mdItalicRE.ReplaceAllStringFunc(s, func(match string) string {
		parts := mdItalicRE.FindStringSubmatch(match)
		return tui.Italic() + parts[1] + tui.Reset()
	})
	return s
}

func (m *MarkdownView) layoutLines(width int) []string {
	caps := m.theme.ColorCapabilities()
	uni := m.theme.UnicodeEnabled()
	if m.cachedW == width && m.cachedUni == uni && m.cachedCols == caps {
		return m.cachedLines
	}
	colors := m.theme.CurrentTheme().Colors
	rawLines := strings.Split(strings.ReplaceAll(m.markdown, "\r\n", "\n"), "\n")
	var out []string
	inCode := false
	codeLang := ""

	for i := 0; i < len(rawLines); i++ {
		line := rawLines[i]
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			if !inCode {
				inCode = true
				codeLang = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
				header := "─── " + codeLang + " "
				if !uni {
					header = "--- " + codeLang + " "
				}
				if width > tui.VisibleLength(header) {
					ch := "─"
					if !uni {
						ch = "-"
					}
					header += strings.Repeat(ch, width-tui.VisibleLength(header))
				}
				if caps > 0 {
					header = tui.Dim() + header + tui.Reset()
				}
				out = append(out, header)
			} else {
				inCode = false
				ch := "─"
				if !uni {
					ch = "-"
				}
				rule := strings.Repeat(ch, max(1, width))
				if caps > 0 {
					rule = tui.Dim() + rule + tui.Reset()
				}
				out = append(out, rule)
			}
			continue
		}
		if inCode {
			cLine := "  " + line
			if caps > 0 {
				cLine = tui.SetForegroundColor(colors.Info) + cLine + tui.Reset()
			}
			out = append(out, cLine)
			continue
		}

		// Horizontal rule.
		if isMarkdownRule(line) {
			ch := "─"
			if !uni {
				ch = "-"
			}
			out = append(out, strings.Repeat(ch, max(1, width)))
			continue
		}

		// Pipe table.
		if strings.Contains(line, "|") && i+1 < len(rawLines) && mdTblSepRE.MatchString(rawLines[i+1]) {
			sep := "│"
			hch := "─"
			if !uni {
				sep = "|"
				hch = "-"
			}
			hdr := splitMDTable(line)
			i++ // skip separator line
			var rows [][]string
			for i+1 < len(rawLines) && strings.Contains(rawLines[i+1], "|") {
				i++
				rows = append(rows, splitMDTable(rawLines[i]))
			}
			colW := make([]int, len(hdr))
			for c, h := range hdr {
				colW[c] = max(3, tui.VisibleLength(h))
			}
			for _, r := range rows {
				for c := 0; c < len(colW) && c < len(r); c++ {
					if l := tui.VisibleLength(r[c]); l > colW[c] {
						colW[c] = l
					}
				}
			}
			fmtRow := func(cells []string, bold bool) string {
				parts := make([]string, len(colW))
				for c := range colW {
					txt := ""
					if c < len(cells) {
						txt = cells[c]
					}
					parts[c] = tui.Fit(txt, colW[c])
				}
				s := strings.Join(parts, " "+sep+" ")
				if bold {
					return tui.Bold() + s + tui.Reset()
				}
				return s
			}
			out = append(out, fmtRow(hdr, true))
			ruleParts := make([]string, len(colW))
			for c, cw := range colW {
				ruleParts[c] = strings.Repeat(hch, cw)
			}
			out = append(out, strings.Join(ruleParts, hch+hch+hch))
			for _, r := range rows {
				out = append(out, fmtRow(r, false))
			}
			continue
		}

		// ATX Heading.
		if strings.HasPrefix(line, "#") {
			level := 0
			for level < len(line) && line[level] == '#' {
				level++
			}
			if level > 0 && level <= 6 && level < len(line) && line[level] == ' ' {
				text := strings.TrimSpace(line[level+1:])
				styled := m.styleInline(text, caps, colors)
				if caps > 0 {
					col := colors.Primary
					if level >= 2 {
						col = colors.Info
					}
					styled = tui.Bold() + tui.SetForegroundColor(col) + styled + tui.Reset()
					if level == 1 {
						styled = tui.Underline() + styled + tui.Reset()
					}
				} else {
					styled = tui.Bold() + styled + tui.Reset()
				}
				out = append(out, styled)
				continue
			}
		}

		// Blockquote.
		if strings.HasPrefix(trimmed, ">") {
			body := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			bar := "▎ "
			if !uni {
				bar = "| "
			}
			if caps > 0 {
				bar = tui.SetForegroundColor(colors.Muted) + bar + tui.Reset()
			}
			for _, wLine := range tui.WrapText(m.styleInline(body, caps, colors), max(1, width-2)) {
				out = append(out, bar+wLine)
			}
			continue
		}

		// List item.
		if mParts := mdListRE.FindStringSubmatch(line); mParts != nil {
			indent := mParts[1]
			marker := mParts[2]
			if marker == "-" || marker == "*" || marker == "+" {
				if uni {
					marker = "•"
				} else {
					marker = "*"
				}
			}
			prefix := indent + marker + " "
			styled := m.styleInline(mParts[3], caps, colors)
			for wi, wl := range tui.WrapText(styled, max(1, width-tui.VisibleLength(prefix))) {
				if wi == 0 {
					out = append(out, prefix+wl)
				} else {
					out = append(out, strings.Repeat(" ", tui.VisibleLength(prefix))+wl)
				}
			}
			continue
		}

		if trimmed == "" {
			out = append(out, "")
			continue
		}

		styled := m.styleInline(line, caps, colors)
		out = append(out, tui.WrapText(styled, max(1, width))...)
	}

	m.cachedLines = out
	m.cachedW = width
	m.cachedUni = uni
	m.cachedCols = caps
	return out
}

func splitMDTable(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func (m *MarkdownView) HandleInput(ev tui.InputEvent) bool {
	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MouseScroll {
		if ev.Mouse.Button == tui.MouseWheelUp {
			m.ScrollBy(-m.options.ScrollStep)
			return true
		}
		if ev.Mouse.Button == tui.MouseWheelDown {
			m.ScrollBy(m.options.ScrollStep)
			return true
		}
	}
	if ev.Type != tui.EventKey {
		return false
	}
	_, vh, _ := m.contentDims()
	switch ev.Key {
	case "up", "k":
		m.ScrollBy(-m.options.ScrollStep)
		return true
	case "down", "j":
		m.ScrollBy(m.options.ScrollStep)
		return true
	case "pageup":
		m.ScrollBy(-max(1, vh))
		return true
	case "pagedown":
		m.ScrollBy(max(1, vh))
		return true
	case "home":
		m.ScrollToTop()
		return true
	case "end":
		m.ScrollToBottom()
		return true
	}
	return false
}

func (m *MarkdownView) Render() string {
	defer m.MarkClean()
	sz := m.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	tw, vh, barW := m.contentDims()
	rendered := m.layoutLines(tw)
	maxOff := max(0, len(rendered)-vh)
	if m.scrollY > maxOff {
		m.scrollY = maxOff
	}
	caps := m.theme.ColorCapabilities()
	colors := m.theme.CurrentTheme().Colors
	border := m.hasBorder() && w >= 2 && h >= 2
	pad := strings.Repeat(" ", m.options.Padding)

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	innerW := w
	if border {
		innerW = w - 2
		chars = m.theme.EffectiveBorderChars(m.options.BorderStyle)
		if caps > 0 {
			col := colors.Border
			if m.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if m.options.Title != "" && innerW >= 2 {
			t := tui.Truncate(" "+m.options.Title+" ", innerW, "")
			twl := tui.VisibleLength(t)
			padL := 1
			if innerW <= twl {
				padL = 0
			}
			padR := max(0, innerW-padL-twl)
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)
	}

	for r := 0; r < vh; r++ {
		idx := m.scrollY + r
		row := ""
		if idx < len(rendered) {
			row = tui.Fit(rendered[idx], tw)
		} else {
			row = strings.Repeat(" ", tw)
		}
		full := pad + row + pad
		if barW > 0 {
			if len(rendered) > vh {
				thumbSize := max(1, (vh*vh)/len(rendered))
				thumbStart := (m.scrollY * (vh - thumbSize)) / max(1, maxOff)
				ch := "░"
				if r >= thumbStart && r < thumbStart+thumbSize {
					ch = "█"
				}
				if !m.theme.UnicodeEnabled() {
					if ch == "█" {
						ch = "#"
					} else {
						ch = "|"
					}
				}
				full += ch
			} else {
				full += " "
			}
		}
		if border {
			lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(full, innerW)+bStart+chars.Vertical+bEnd)
		} else {
			lines = append(lines, tui.Fit(full, innerW))
		}
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}
	return tui.FitFrame(lines, w, h)
}
