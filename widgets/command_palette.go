package widgets

import (
	"slices"
	"sort"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// PaletteCommand describes an executable entry in CommandPalette.
type PaletteCommand struct {
	ID          string
	Title       string
	Description string
	Category    string
	Shortcut    []string
	Keywords    []string
	Action      func()
}

// CommandPaletteOptions configures a CommandPalette.
type CommandPaletteOptions struct {
	Placeholder    string
	MaxResults     int
	ShowShortcuts  *bool
	ShowCategories *bool
	Commands       []PaletteCommand
	OnExecute      func(PaletteCommand)
	OnClose        func()
}

var paletteKeyNames = map[string]string{
	"ctrl": "Ctrl", "control": "Ctrl", "cmd": "Cmd", "meta": "Meta",
	"alt": "Alt", "shift": "Shift", "enter": "Enter", "esc": "Esc",
	"escape": "Esc", "tab": "Tab", "space": "Space", "backspace": "Backspace",
	"delete": "Del", "up": "↑", "down": "↓", "left": "←", "right": "→",
}

// FormatShortcut renders key slices such as ["ctrl", "k"] as "Ctrl+K".
func FormatShortcut(keys []string) string {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		trimmed := strings.TrimSpace(k)
		if trimmed == "" {
			continue
		}
		if named, ok := paletteKeyNames[strings.ToLower(trimmed)]; ok {
			parts = append(parts, named)
		} else if len([]rune(trimmed)) == 1 {
			parts = append(parts, strings.ToUpper(trimmed))
		} else {
			parts = append(parts, strings.ToUpper(trimmed[:1])+trimmed[1:])
		}
	}
	return strings.Join(parts, "+")
}

type scoredCommand struct {
	cmd   PaletteCommand
	score int
}

// CommandPalette is a fuzzy-searchable command launcher overlay.
type CommandPalette struct {
	tui.BaseComponent
	commands  []PaletteCommand
	results   []scoredCommand
	query     []rune
	cursor    int
	scrollOff int
	open      bool
	options   CommandPaletteOptions
	theme     *tui.ThemeManager
}

// NewCommandPalette creates a CommandPalette component.
func NewCommandPalette(id string, opts ...CommandPaletteOptions) *CommandPalette {
	var cfg CommandPaletteOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Placeholder == "" {
		cfg.Placeholder = "Type a command..."
	}
	if cfg.MaxResults <= 0 {
		cfg.MaxResults = 12
	}
	cp := &CommandPalette{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 14}),
		commands:      slices.Clone(cfg.Commands),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	cp.SetVisible(false)
	cp.search()
	return cp
}

func (cp *CommandPalette) Show() {
	cp.open = true
	cp.SetVisible(true)
	cp.query = nil
	cp.cursor = 0
	cp.scrollOff = 0
	cp.search()
	cp.Focus()
	cp.MarkDirty()
}

func (cp *CommandPalette) Hide() {
	if !cp.open {
		return
	}
	cp.open = false
	cp.SetVisible(false)
	cp.Blur()
	cp.MarkDirty()
	if cp.options.OnClose != nil {
		cp.options.OnClose()
	}
}

func (cp *CommandPalette) IsOpen() bool                      { return cp.open }
func (cp *CommandPalette) SetOnExecute(fn func(PaletteCommand)) { cp.options.OnExecute = fn }
func (cp *CommandPalette) SetOnClose(fn func())                 { cp.options.OnClose = fn }

func (cp *CommandPalette) SetCommands(cmds []PaletteCommand) {
	cp.commands = slices.Clone(cmds)
	cp.search()
	cp.MarkDirty()
}

func (cp *CommandPalette) AddCommand(cmd PaletteCommand) {
	cp.commands = append(cp.commands, cmd)
	cp.search()
	cp.MarkDirty()
}

func (cp *CommandPalette) Query() string { return string(cp.query) }

func (cp *CommandPalette) SetQuery(q string) {
	cp.query = []rune(q)
	cp.cursor = 0
	cp.scrollOff = 0
	cp.search()
	cp.MarkDirty()
}

func (cp *CommandPalette) Results() []PaletteCommand {
	out := make([]PaletteCommand, len(cp.results))
	for i, r := range cp.results {
		out[i] = r.cmd
	}
	return out
}

func (cp *CommandPalette) SelectedCommand() *PaletteCommand {
	if cp.cursor < 0 || cp.cursor >= len(cp.results) {
		return nil
	}
	c := cp.results[cp.cursor].cmd
	return &c
}

func fuzzyScore(query, target string) (int, bool) {
	q := strings.ToLower(query)
	t := strings.ToLower(target)
	if q == "" {
		return 1, true
	}
	if strings.Contains(t, q) {
		if strings.HasPrefix(t, q) {
			return 200 - len(t), true
		}
		return 100 - strings.Index(t, q), true
	}
	// Subsequence match.
	score := 0
	qi := 0
	qRunes := []rune(q)
	consecutive := 0
	for _, r := range t {
		if qi < len(qRunes) && r == qRunes[qi] {
			consecutive++
			score += 5 + consecutive*2
			qi++
		} else {
			consecutive = 0
		}
	}
	if qi == len(qRunes) {
		return score, true
	}
	return 0, false
}

func (cp *CommandPalette) search() {
	q := string(cp.query)
	cp.results = cp.results[:0]
	for _, cmd := range cp.commands {
		best, ok := fuzzyScore(q, cmd.Title)
		if dScore, dOk := fuzzyScore(q, cmd.Description); dOk && (!ok || dScore-10 > best) {
			best, ok = dScore-10, true
		}
		if cScore, cOk := fuzzyScore(q, cmd.Category); cOk && (!ok || cScore-15 > best) {
			best, ok = cScore-15, true
		}
		for _, kw := range cmd.Keywords {
			if kScore, kOk := fuzzyScore(q, kw); kOk && (!ok || kScore-5 > best) {
				best, ok = kScore-5, true
			}
		}
		if ok {
			cp.results = append(cp.results, scoredCommand{cmd: cmd, score: best})
		}
	}
	if q != "" {
		sort.SliceStable(cp.results, func(i, j int) bool {
			return cp.results[i].score > cp.results[j].score
		})
	}
	if len(cp.results) > cp.options.MaxResults {
		cp.results = cp.results[:cp.options.MaxResults]
	}
	if cp.cursor >= len(cp.results) {
		cp.cursor = max(0, len(cp.results)-1)
	}
}

func (cp *CommandPalette) HandleInput(ev tui.InputEvent) bool {
	if !cp.open {
		return false
	}
	if ev.Type == tui.EventPaste {
		cp.query = append(cp.query, []rune(ev.Text)...)
		cp.cursor = 0
		cp.scrollOff = 0
		cp.search()
		cp.MarkDirty()
		return true
	}
	if ev.Type != tui.EventKey {
		return false
	}

	switch ev.Key {
	case "escape":
		cp.Hide()
		return true
	case "up":
		if len(cp.results) > 0 {
			cp.cursor = (cp.cursor - 1 + len(cp.results)) % len(cp.results)
			cp.ensureVisible()
			cp.MarkDirty()
		}
		return true
	case "down":
		if len(cp.results) > 0 {
			cp.cursor = (cp.cursor + 1) % len(cp.results)
			cp.ensureVisible()
			cp.MarkDirty()
		}
		return true
	case "enter":
		if cmd := cp.SelectedCommand(); cmd != nil {
			cp.Hide()
			if cmd.Action != nil {
				cmd.Action()
			}
			if cp.options.OnExecute != nil {
				cp.options.OnExecute(*cmd)
			}
		}
		return true
	case "backspace":
		if len(cp.query) > 0 {
			cp.query = cp.query[:len(cp.query)-1]
			cp.cursor = 0
			cp.scrollOff = 0
			cp.search()
			cp.MarkDirty()
		}
		return true
	case "space":
		cp.query = append(cp.query, ' ')
		cp.cursor = 0
		cp.scrollOff = 0
		cp.search()
		cp.MarkDirty()
		return true
	}
	if !ev.Ctrl && !ev.Alt && len([]rune(ev.Key)) == 1 {
		cp.query = append(cp.query, []rune(ev.Key)[0])
		cp.cursor = 0
		cp.scrollOff = 0
		cp.search()
		cp.MarkDirty()
		return true
	}
	return false
}

func (cp *CommandPalette) listHeight() int {
	return max(0, cp.Size().Height-4) // border(2) + input(1) + sep(1)
}

func (cp *CommandPalette) ensureVisible() {
	lh := cp.listHeight()
	if lh <= 0 {
		return
	}
	if cp.cursor < cp.scrollOff {
		cp.scrollOff = cp.cursor
	} else if cp.cursor >= cp.scrollOff+lh {
		cp.scrollOff = cp.cursor - lh + 1
	}
}

func (cp *CommandPalette) Render() string {
	defer cp.MarkClean()
	sz := cp.Size()
	w, h := sz.Width, sz.Height
	if w < 4 || h < 4 {
		return tui.FitFrame(nil, w, h)
	}
	cp.ensureVisible()

	caps := cp.theme.ColorCapabilities()
	colors := cp.theme.CurrentTheme().Colors
	chars := cp.theme.EffectiveBorderChars(tui.BorderRounded)
	innerW := w - 2
	bStart, bEnd := "", ""
	if caps > 0 {
		bStart = tui.SetForegroundColor(colors.Focus)
		bEnd = tui.Reset()
	}

	var lines []string
	lines = append(lines, bStart+chars.TopLeft+strings.Repeat(chars.Horizontal, innerW)+chars.TopRight+bEnd)

	qStr := string(cp.query)
	prompt := "> "
	if qStr == "" {
		ph := cp.options.Placeholder
		if caps > 0 {
			ph = tui.Dim() + ph + tui.Reset()
		}
		prompt += ph
	} else {
		prompt += qStr + "_"
	}
	lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(prompt, innerW)+bStart+chars.Vertical+bEnd)
	lines = append(lines, bStart+chars.LeftT+strings.Repeat(chars.Horizontal, innerW)+chars.RightT+bEnd)

	lh := cp.listHeight()
	showShortcuts := boolOpt(cp.options.ShowShortcuts, true)
	showCategories := boolOpt(cp.options.ShowCategories, true)

	for r := 0; r < lh; r++ {
		idx := cp.scrollOff + r
		if idx >= len(cp.results) {
			if r == 0 && len(cp.results) == 0 {
				msg := " No matching commands"
				if caps > 0 {
					msg = tui.Dim() + msg + tui.Reset()
				}
				lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(msg, innerW)+bStart+chars.Vertical+bEnd)
			} else {
				lines = append(lines, bStart+chars.Vertical+bEnd+strings.Repeat(" ", innerW)+bStart+chars.Vertical+bEnd)
			}
			continue
		}
		cmd := cp.results[idx].cmd
		left := " " + cmd.Title
		if showCategories && cmd.Category != "" {
			left = " " + cmd.Category + ": " + cmd.Title
		}
		right := ""
		if showShortcuts && len(cmd.Shortcut) > 0 {
			right = FormatShortcut(cmd.Shortcut) + " "
		}
		avail := max(0, innerW-tui.VisibleLength(right))
		lPart := tui.Truncate(left, avail, "…")
		gap := max(0, innerW-tui.VisibleLength(lPart)-tui.VisibleLength(right))
		row := lPart + strings.Repeat(" ", gap) + right
		if idx == cp.cursor {
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + tui.Fit(row, innerW) + tui.Reset()
			} else {
				row = tui.Reverse() + tui.Fit(row, innerW) + tui.Reset()
			}
		}
		lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(row, innerW)+bStart+chars.Vertical+bEnd)
	}

	lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	return tui.FitFrame(lines, w, h)
}
