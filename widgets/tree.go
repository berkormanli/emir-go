package widgets

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// TreeNode represents a node in a hierarchical Tree widget.
type TreeNode struct {
	ID       string
	Label    string
	Icon     string
	Children []*TreeNode
	Expanded bool
	Disabled bool
	Data     any
}

// TreeOptions configures a Tree widget.
type TreeOptions struct {
	Nodes       []*TreeNode
	ShowIcons   *bool
	ShowLines   *bool
	MultiSelect bool
}

type flatTreeNode struct {
	node   *TreeNode
	depth  int
	last   bool
	guides []bool
}

// Tree renders a collapsible hierarchical tree with guide lines, scrolling,
// and keyboard navigation.
type Tree struct {
	tui.BaseComponent
	roots         []*TreeNode
	options       TreeOptions
	expanded      map[string]bool
	selectedIDs   map[string]bool
	visible       []flatTreeNode
	cursor        int
	scrollOff     int
	theme         *tui.ThemeManager
	onSelect      func(*TreeNode)
	onToggle      func(*TreeNode, bool)
}

// NewTree creates a Tree component.
func NewTree(id string, opts ...TreeOptions) *Tree {
	var cfg TreeOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	t := &Tree{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 40, Height: 15}),
		roots:         slices.Clone(cfg.Nodes),
		options:       cfg,
		expanded:      make(map[string]bool),
		selectedIDs:   make(map[string]bool),
		theme:         tui.DefaultThemeManager(),
	}
	t.seedExpanded(t.roots)
	t.rebuild()
	return t
}

func (t *Tree) seedExpanded(nodes []*TreeNode) {
	for _, n := range nodes {
		if n.Expanded {
			t.expanded[n.ID] = true
		}
		t.seedExpanded(n.Children)
	}
}

func (t *Tree) SetOnSelect(fn func(*TreeNode))       { t.onSelect = fn }
func (t *Tree) SetOnToggle(fn func(*TreeNode, bool)) { t.onToggle = fn }

func (t *Tree) SetNodes(nodes []*TreeNode) {
	t.roots = slices.Clone(nodes)
	t.expanded = make(map[string]bool)
	t.seedExpanded(t.roots)
	t.cursor = 0
	t.scrollOff = 0
	t.rebuild()
	t.MarkDirty()
}

func (t *Tree) findNode(nodes []*TreeNode, id string) *TreeNode {
	for _, n := range nodes {
		if n.ID == id {
			return n
		}
		if found := t.findNode(n.Children, id); found != nil {
			return found
		}
	}
	return nil
}

func (t *Tree) Expand(id string) {
	if n := t.findNode(t.roots, id); n != nil && len(n.Children) > 0 {
		t.expanded[id] = true
		t.rebuild()
		if t.onToggle != nil {
			t.onToggle(n, true)
		}
		t.MarkDirty()
	}
}

func (t *Tree) Collapse(id string) {
	if n := t.findNode(t.roots, id); n != nil {
		delete(t.expanded, id)
		t.rebuild()
		if t.onToggle != nil {
			t.onToggle(n, false)
		}
		t.MarkDirty()
	}
}

func (t *Tree) Toggle(id string) {
	if t.expanded[id] {
		t.Collapse(id)
	} else {
		t.Expand(id)
	}
}

func (t *Tree) ExpandAll() {
	var walk func([]*TreeNode)
	walk = func(ns []*TreeNode) {
		for _, n := range ns {
			if len(n.Children) > 0 {
				t.expanded[n.ID] = true
				walk(n.Children)
			}
		}
	}
	walk(t.roots)
	t.rebuild()
	t.MarkDirty()
}

func (t *Tree) CollapseAll() {
	t.expanded = make(map[string]bool)
	t.cursor = 0
	t.scrollOff = 0
	t.rebuild()
	t.MarkDirty()
}

func (t *Tree) SelectedNode() *TreeNode {
	if t.cursor < 0 || t.cursor >= len(t.visible) {
		return nil
	}
	return t.visible[t.cursor].node
}

func (t *Tree) SelectedIDs() []string {
	var out []string
	for id, ok := range t.selectedIDs {
		if ok {
			out = append(out, id)
		}
	}
	return out
}

func (t *Tree) rebuild() {
	t.visible = t.visible[:0]
	var walk func([]*TreeNode, int, []bool)
	walk = func(nodes []*TreeNode, depth int, guides []bool) {
		for i, n := range nodes {
			isLast := i == len(nodes)-1
			g := slices.Clone(guides)
			t.visible = append(t.visible, flatTreeNode{
				node:   n,
				depth:  depth,
				last:   isLast,
				guides: g,
			})
			if len(n.Children) > 0 && t.expanded[n.ID] {
				nextGuides := g
				if depth > 0 {
					nextGuides = append(nextGuides, !isLast)
				}
				walk(n.Children, depth+1, nextGuides)
			}
		}
	}
	walk(t.roots, 0, nil)
	if t.cursor >= len(t.visible) {
		t.cursor = max(0, len(t.visible)-1)
	}
}

func (t *Tree) ensureVisible() {
	h := t.Size().Height
	if h <= 0 {
		return
	}
	if t.cursor < t.scrollOff {
		t.scrollOff = t.cursor
	} else if t.cursor >= t.scrollOff+h {
		t.scrollOff = t.cursor - h + 1
	}
	maxOff := max(0, len(t.visible)-h)
	if t.scrollOff > maxOff {
		t.scrollOff = maxOff
	}
}

func (t *Tree) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey || len(t.visible) == 0 {
		return false
	}
	cur := t.visible[t.cursor].node
	switch ev.Key {
	case "up", "k":
		if t.cursor > 0 {
			t.cursor--
			t.ensureVisible()
			t.MarkDirty()
		}
		return true
	case "down", "j":
		if t.cursor < len(t.visible)-1 {
			t.cursor++
			t.ensureVisible()
			t.MarkDirty()
		}
		return true
	case "home":
		t.cursor = 0
		t.ensureVisible()
		t.MarkDirty()
		return true
	case "end":
		t.cursor = len(t.visible) - 1
		t.ensureVisible()
		t.MarkDirty()
		return true
	case "right", "l":
		if len(cur.Children) > 0 && !t.expanded[cur.ID] {
			t.Expand(cur.ID)
			return true
		}
	case "left", "h":
		if len(cur.Children) > 0 && t.expanded[cur.ID] {
			t.Collapse(cur.ID)
			return true
		}
	case "enter":
		if cur.Disabled {
			return false
		}
		if len(cur.Children) > 0 {
			t.Toggle(cur.ID)
		}
		if t.onSelect != nil {
			t.onSelect(cur)
		}
		return true
	case "space", " ":
		if cur.Disabled {
			return false
		}
		if t.options.MultiSelect {
			if t.selectedIDs[cur.ID] {
				delete(t.selectedIDs, cur.ID)
			} else {
				t.selectedIDs[cur.ID] = true
			}
			t.MarkDirty()
			return true
		}
		if len(cur.Children) > 0 {
			t.Toggle(cur.ID)
			return true
		}
	}
	return false
}

func (t *Tree) Render() string {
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
	showLines := boolOpt(t.options.ShowLines, true)
	showIcons := boolOpt(t.options.ShowIcons, true)

	lines := make([]string, 0, h)
	for r := 0; r < h; r++ {
		idx := t.scrollOff + r
		if idx >= len(t.visible) {
			lines = append(lines, strings.Repeat(" ", w))
			continue
		}
		item := t.visible[idx]
		var prefix strings.Builder
		if showLines && item.depth > 0 {
			for _, cont := range item.guides {
				if cont {
					if unicode {
						prefix.WriteString("│ ")
					} else {
						prefix.WriteString("| ")
					}
				} else {
					prefix.WriteString("  ")
				}
			}
			if item.last {
				if unicode {
					prefix.WriteString("└─")
				} else {
					prefix.WriteString("`-")
				}
			} else {
				if unicode {
					prefix.WriteString("├─")
				} else {
					prefix.WriteString("|-")
				}
			}
		} else if item.depth > 0 {
			prefix.WriteString(strings.Repeat("  ", item.depth))
		}

		marker := "  "
		if len(item.node.Children) > 0 {
			if t.expanded[item.node.ID] {
				if unicode {
					marker = "▾ "
				} else {
					marker = "v "
				}
			} else {
				if unicode {
					marker = "▸ "
				} else {
					marker = "> "
				}
			}
		}
		label := item.node.Label
		if showIcons && item.node.Icon != "" {
			label = item.node.Icon + " " + label
		}
		row := tui.Fit(prefix.String()+marker+label, w)

		switch {
		case idx == t.cursor && t.Focused():
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + row + tui.Reset()
			} else {
				row = tui.Reverse() + row + tui.Reset()
			}
		case t.selectedIDs[item.node.ID]:
			if caps > 0 {
				row = tui.Bold() + tui.SetForegroundColor(colors.Success) + row + tui.Reset()
			} else {
				row = tui.Bold() + row + tui.Reset()
			}
		case item.node.Disabled:
			if caps > 0 {
				row = tui.Dim() + tui.SetForegroundColor(colors.TextDisabled) + row + tui.Reset()
			}
		}
		lines = append(lines, row)
	}
	return tui.FitFrame(lines, w, h)
}
