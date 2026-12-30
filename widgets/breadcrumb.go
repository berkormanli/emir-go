package widgets

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// BreadcrumbItem represents one segment in a Breadcrumb trail.
type BreadcrumbItem struct {
	ID       string
	Label    string
	Icon     string
	Disabled bool
}

// BreadcrumbOptions configures a Breadcrumb widget.
type BreadcrumbOptions struct {
	Items     []BreadcrumbItem
	Separator string
	OnSelect  func(BreadcrumbItem, int)
}

// Breadcrumb renders a navigable path trail that collapses middle items to `…`
// when width is narrow.
type Breadcrumb struct {
	tui.BaseComponent
	items     []BreadcrumbItem
	separator string
	active    int
	onSelect  func(BreadcrumbItem, int)
	theme     *tui.ThemeManager
}

// NewBreadcrumb creates a Breadcrumb component.
func NewBreadcrumb(id string, opts ...BreadcrumbOptions) *Breadcrumb {
	var cfg BreadcrumbOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	items := slices.Clone(cfg.Items)
	active := max(0, len(items)-1)
	return &Breadcrumb{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 60, Height: 1}),
		items:         items,
		separator:     cfg.Separator,
		active:        active,
		onSelect:      cfg.OnSelect,
		theme:         tui.DefaultThemeManager(),
	}
}

func (b *Breadcrumb) SetItems(items []BreadcrumbItem) {
	b.items = slices.Clone(items)
	b.active = max(0, len(b.items)-1)
	b.MarkDirty()
}

func (b *Breadcrumb) ActiveIndex() int                       { return b.active }
func (b *Breadcrumb) SetOnSelect(fn func(BreadcrumbItem, int)) { b.onSelect = fn }

func (b *Breadcrumb) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey || len(b.items) == 0 {
		return false
	}
	switch ev.Key {
	case "left", "h":
		for i := b.active - 1; i >= 0; i-- {
			if !b.items[i].Disabled {
				b.active = i
				b.MarkDirty()
				return true
			}
		}
		return true
	case "right", "l":
		for i := b.active + 1; i < len(b.items); i++ {
			if !b.items[i].Disabled {
				b.active = i
				b.MarkDirty()
				return true
			}
		}
		return true
	case "enter", "space", " ":
		if b.active >= 0 && b.active < len(b.items) && !b.items[b.active].Disabled && b.onSelect != nil {
			b.onSelect(b.items[b.active], b.active)
			return true
		}
	}
	return false
}

func (b *Breadcrumb) Render() string {
	defer b.MarkClean()
	sz := b.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 || len(b.items) == 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := b.theme.ColorCapabilities()
	colors := b.theme.CurrentTheme().Colors
	uni := b.theme.UnicodeEnabled()
	sep := b.separator
	if sep == "" {
		if uni {
			sep = " › "
		} else {
			sep = " > "
		}
	}

	formatItem := func(idx int) string {
		it := b.items[idx]
		txt := it.Label
		if it.Icon != "" {
			txt = it.Icon + " " + txt
		}
		if idx == b.active {
			if caps > 0 {
				return tui.Bold() + tui.SetForegroundColor(colors.Primary) + txt + tui.Reset()
			}
			return tui.Bold() + txt + tui.Reset()
		}
		if it.Disabled && caps > 0 {
			return tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + txt + tui.Reset()
		}
		return txt
	}

	parts := make([]string, len(b.items))
	for i := range b.items {
		parts[i] = formatItem(i)
	}
	full := strings.Join(parts, sep)
	if tui.VisibleLength(full) > w && len(b.items) > 2 {
		ell := "…"
		if !uni {
			ell = "..."
		}
		full = parts[0] + sep + ell + sep + parts[len(parts)-1]
	}

	return tui.FitFrame([]string{full}, w, h)
}
