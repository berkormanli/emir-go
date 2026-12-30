package widgets

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// AccordionItem defines a collapsible section inside an Accordion.
type AccordionItem struct {
	ID       string
	Title    string
	Content  string
	Icon     string
	Expanded bool
	Disabled bool
}

// AccordionOptions configures an Accordion component.
type AccordionOptions struct {
	Items    []AccordionItem
	Multiple bool
	Wrap     *bool
}

// Accordion renders collapsible sections with single or multi-expand mode.
type Accordion struct {
	tui.BaseComponent
	items     []AccordionItem
	expanded  map[string]bool
	options   AccordionOptions
	cursor    int
	scrollOff int
	theme     *tui.ThemeManager
}

// NewAccordion creates an Accordion component.
func NewAccordion(id string, opts ...AccordionOptions) *Accordion {
	var cfg AccordionOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	a := &Accordion{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 50, Height: 12}),
		items:         slices.Clone(cfg.Items),
		expanded:      make(map[string]bool),
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	for _, it := range a.items {
		if it.Expanded {
			a.expanded[it.ID] = true
			if !cfg.Multiple {
				break
			}
		}
	}
	return a
}

func (a *Accordion) IsExpanded(id string) bool { return a.expanded[id] }

func (a *Accordion) Expand(id string) {
	if !a.options.Multiple {
		a.expanded = make(map[string]bool)
	}
	a.expanded[id] = true
	a.MarkDirty()
}

func (a *Accordion) Collapse(id string) {
	delete(a.expanded, id)
	a.MarkDirty()
}

func (a *Accordion) Toggle(id string) {
	if a.expanded[id] {
		a.Collapse(id)
	} else {
		a.Expand(id)
	}
}

func (a *Accordion) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey || len(a.items) == 0 {
		return false
	}
	switch ev.Key {
	case "up", "k":
		a.cursor = (a.cursor - 1 + len(a.items)) % len(a.items)
		a.MarkDirty()
		return true
	case "down", "j":
		a.cursor = (a.cursor + 1) % len(a.items)
		a.MarkDirty()
		return true
	case "enter", "space", " ":
		it := a.items[a.cursor]
		if !it.Disabled {
			a.Toggle(it.ID)
			return true
		}
	}
	return false
}

func (a *Accordion) Render() string {
	defer a.MarkClean()
	sz := a.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := a.theme.ColorCapabilities()
	colors := a.theme.CurrentTheme().Colors
	uni := a.theme.UnicodeEnabled()
	wrap := boolOpt(a.options.Wrap, true)

	var lines []string
	for i, it := range a.items {
		arrow := "▸ "
		if a.expanded[it.ID] {
			arrow = "▾ "
		}
		if !uni {
			if a.expanded[it.ID] {
				arrow = "v "
			} else {
				arrow = "> "
			}
		}
		title := arrow
		if it.Icon != "" {
			title += it.Icon + " "
		}
		title += it.Title
		row := tui.Fit(title, w)
		if i == a.cursor && a.Focused() {
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
			} else {
				row = tui.Reverse() + row + tui.Reset()
			}
		} else if it.Disabled && caps > 0 {
			row = tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + row + tui.Reset()
		} else if caps > 0 {
			row = tui.Bold() + row + tui.Reset()
		}
		lines = append(lines, row)

		if a.expanded[it.ID] && it.Content != "" {
			bodyW := max(1, w-2)
			var bodyLines []string
			if wrap {
				bodyLines = tui.WrapText(it.Content, bodyW)
			} else {
				bodyLines = strings.Split(it.Content, "\n")
			}
			for _, bl := range bodyLines {
				lines = append(lines, tui.Fit("  "+bl, w))
			}
		}
	}

	if a.scrollOff > max(0, len(lines)-h) {
		a.scrollOff = max(0, len(lines)-h)
	}
	if a.scrollOff > 0 && a.scrollOff < len(lines) {
		lines = lines[a.scrollOff:]
	}
	return tui.FitFrame(lines, w, h)
}
