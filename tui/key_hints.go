package tui

import (
	"slices"
	"strings"
)

// KeyHint describes a single shortcut entry rendered in KeyHints.
type KeyHint struct {
	Key      string
	Label    string
	Priority int // Higher priority hints are kept first when space is limited.
	Disabled bool
}

// KeyHintsOptions configures a KeyHints bar.
type KeyHintsOptions struct {
	Hints     []KeyHint
	Separator string
	Align     TextAlign
	Wrap      bool
	KeyStyle  string // "bold" (default), "pill", or "reverse"
}

// KeyHints is a compact, non-focusable shortcut footer bar that adapts to
// narrow widths by dropping lower-priority hints or wrapping.
type KeyHints struct {
	BaseComponent
	hints     []KeyHint
	separator string
	align     TextAlign
	wrap      bool
	keyStyle  string
	theme     *ThemeManager
}

// NewKeyHints creates a KeyHints component.
func NewKeyHints(id string, opts ...KeyHintsOptions) *KeyHints {
	var cfg KeyHintsOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Separator == "" {
		cfg.Separator = " • "
	}
	if cfg.Align == "" {
		cfg.Align = TextAlignLeft
	}
	if cfg.KeyStyle == "" {
		cfg.KeyStyle = "bold"
	}
	kh := &KeyHints{
		BaseComponent: NewBaseComponent(id, Position{}, Size{Width: 80, Height: 1}),
		hints:         slices.Clone(cfg.Hints),
		separator:     cfg.Separator,
		align:         cfg.Align,
		wrap:          cfg.Wrap,
		keyStyle:      cfg.KeyStyle,
		theme:         DefaultThemeManager(),
	}
	kh.SetFocusable(false)
	return kh
}

// SetHints replaces all hints.
func (k *KeyHints) SetHints(hints []KeyHint) {
	k.hints = slices.Clone(hints)
	k.MarkDirty()
}

// Hints returns a copy of the configured hints.
func (k *KeyHints) Hints() []KeyHint { return slices.Clone(k.hints) }

// AddHint appends a hint.
func (k *KeyHints) AddHint(hint KeyHint) {
	k.hints = append(k.hints, hint)
	k.MarkDirty()
}

// RemoveHint removes all hints matching key.
func (k *KeyHints) RemoveHint(key string) {
	next := make([]KeyHint, 0, len(k.hints))
	for _, h := range k.hints {
		if h.Key != key {
			next = append(next, h)
		}
	}
	if len(next) != len(k.hints) {
		k.hints = next
		k.MarkDirty()
	}
}

type formattedHint struct {
	index    int
	priority int
	rendered string
	width    int
}

func (k *KeyHints) formatHint(h KeyHint) (string, int) {
	caps := k.theme.ColorCapabilities()
	colors := k.theme.CurrentTheme().Colors
	var keyText string
	switch k.keyStyle {
	case "pill":
		raw := "[" + h.Key + "]"
		if caps > 0 {
			keyText = Bold() + SetForegroundColor(colors.Primary) + raw + Reset()
		} else {
			keyText = raw
		}
	case "reverse":
		keyText = Reverse() + " " + h.Key + " " + Reset()
	default:
		keyText = Bold() + h.Key + Reset()
	}
	labelText := h.Label
	if caps > 0 {
		labelText = SetForegroundColor(colors.TextSecondary) + h.Label + Reset()
	}
	rendered := keyText + " " + labelText
	return rendered, VisibleLength(rendered)
}

func joinHintWidth(items []formattedHint, sepW int) int {
	if len(items) == 0 {
		return 0
	}
	total := sepW * (len(items) - 1)
	for _, it := range items {
		total += it.width
	}
	return total
}

// Render returns an exact Size().Width × Size().Height frame.
func (k *KeyHints) Render() string {
	defer k.MarkClean()
	w := k.size.Width
	h := k.size.Height
	if w <= 0 || h <= 0 {
		return FitFrame(nil, w, h)
	}

	items := make([]formattedHint, 0, len(k.hints))
	for i, hint := range k.hints {
		if hint.Disabled {
			continue
		}
		rendered, width := k.formatHint(hint)
		items = append(items, formattedHint{
			index:    i,
			priority: hint.Priority,
			rendered: rendered,
			width:    width,
		})
	}

	sep := k.separator
	if !k.theme.UnicodeEnabled() {
		sep = strings.ReplaceAll(sep, "•", "|")
	}
	sepW := VisibleLength(sep)

	var lines []string
	if k.wrap && h > 1 {
		var cur []formattedHint
		curW := 0
		for _, it := range items {
			addW := it.width
			if len(cur) > 0 {
				addW += sepW
			}
			if len(cur) > 0 && curW+addW > w {
				lines = append(lines, alignHorizontal(joinRendered(cur, sep), w, k.align))
				cur = []formattedHint{it}
				curW = it.width
			} else {
				cur = append(cur, it)
				curW += addW
			}
		}
		if len(cur) > 0 {
			lines = append(lines, alignHorizontal(joinRendered(cur, sep), w, k.align))
		}
	} else {
		// Drop lowest-priority hints (right-to-left tie break) until it fits.
		for len(items) > 0 && joinHintWidth(items, sepW) > w {
			dropIdx := 0
			for i := 1; i < len(items); i++ {
				if items[i].priority < items[dropIdx].priority ||
					(items[i].priority == items[dropIdx].priority && items[i].index > items[dropIdx].index) {
					dropIdx = i
				}
			}
			items = append(items[:dropIdx], items[dropIdx+1:]...)
		}
		lines = []string{alignHorizontal(joinRendered(items, sep), w, k.align)}
	}

	return FitFrame(lines, w, h)
}

func joinRendered(items []formattedHint, sep string) string {
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = it.rendered
	}
	return strings.Join(parts, sep)
}
