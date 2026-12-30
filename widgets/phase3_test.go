package widgets_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

func TestTabBarAndStatusBar(t *testing.T) {
	var changed string
	tb := widgets.NewTabBar("tb", widgets.TabBarOptions{
		Tabs: []widgets.Tab{
			{ID: "a", Label: "Alpha", Closable: true},
			{ID: "b", Label: "Beta", Badge: "2"},
			{ID: "c", Label: "Disabled", Disabled: true},
		},
		ShowCloseButtons: true,
		ShowAddButton:    true,
	})
	tb.SetSize(tui.Size{Width: 40, Height: 1})
	tb.SetOnChange(func(tab widgets.Tab) { changed = tab.ID })
	tb.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "right"})
	if tb.ActiveID() != "b" || changed != "b" {
		t.Fatalf("expected active b, got %q (changed=%q)", tb.ActiveID(), changed)
	}
	if !tb.CloseTab("a") || len(tb.Tabs()) != 2 {
		t.Fatalf("expected closable tab removed")
	}
	assertFrameSize(t, tb, 40, 1)

	sb := widgets.NewStatusBar("sb", widgets.StatusBarOptions{
		Items: []widgets.StatusItem{
			{ID: "l", Text: "Ready", Position: "left", Priority: 10},
			{ID: "m", Text: "Verbose details here", Position: "center", Priority: 1},
			{ID: "r", Text: "v0.3", Position: "right", Priority: 8},
		},
		ShowProgressBar: true,
	})
	sb.SetProgress(50)
	sb.SetSize(tui.Size{Width: 32, Height: 1})
	plain := tui.StripANSI(sb.Render())
	if strings.Contains(plain, "Verbose") || !strings.Contains(plain, "Ready") {
		t.Fatalf("expected low-priority item dropped on narrow bar: %q", plain)
	}
	assertFrameSize(t, sb, 32, 1)
}

func TestSplitPaneTreeAndFilePicker(t *testing.T) {
	p1 := tui.NewText("p1", "Left pane")
	p2 := tui.NewText("p2", "Right pane")
	sp := widgets.NewSplitPane("sp", widgets.SplitPaneOptions{
		Orientation: widgets.SplitVertical,
		SplitRatio:  0.5,
		FirstPane:   p1,
		SecondPane:  p2,
	})
	sp.SetSize(tui.Size{Width: 41, Height: 6})
	if len(sp.Children()) != 2 {
		t.Fatalf("expected 2 children, got %d", len(sp.Children()))
	}
	assertFrameSize(t, sp, 41, 6)
	sp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "right", Ctrl: true})
	if sp.SplitRatio() <= 0.5 {
		t.Fatalf("expected split ratio increased, got %f", sp.SplitRatio())
	}
	sp.CollapseFirst()
	if len(sp.Children()) != 1 {
		t.Fatalf("expected 1 child after collapse, got %d", len(sp.Children()))
	}

	tree := widgets.NewTree("tr", widgets.TreeOptions{
		Nodes: []*widgets.TreeNode{
			{ID: "root", Label: "Root", Children: []*widgets.TreeNode{
				{ID: "child", Label: "Child"},
			}},
		},
	})
	tree.SetSize(tui.Size{Width: 30, Height: 6})
	tree.Focus()
	tree.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "right"})
	tree.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	if tree.SelectedNode() == nil || tree.SelectedNode().ID != "child" {
		t.Fatalf("expected child selected, got %+v", tree.SelectedNode())
	}
	assertFrameSize(t, tree, 30, 6)

	var picked widgets.FileEntry
	fp := widgets.NewFilePicker("fp", widgets.FilePickerOptions{
		Directory:  "/demo",
		Extensions: []string{".go"},
		Entries: []widgets.FileEntry{
			{Name: "sub", Path: "/demo/sub", IsDir: true},
			{Name: "main.go", Path: "/demo/main.go", Size: 2048},
			{Name: "notes.txt", Path: "/demo/notes.txt", Size: 100},
		},
		OnSelect: func(e widgets.FileEntry) { picked = e },
	})
	fp.SetSize(tui.Size{Width: 40, Height: 8})
	fp.Focus()
	if len(fp.Entries()) != 2 {
		t.Fatalf("expected 2 filtered entries (dir + .go), got %+v", fp.Entries())
	}
	fp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	fp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if picked.Name != "main.go" {
		t.Fatalf("expected main.go selected, got %+v", picked)
	}
	assertFrameSize(t, fp, 40, 8)
}

func TestCommandPaletteToastLogAndVirtualized(t *testing.T) {
	ran := false
	cp := widgets.NewCommandPalette("cp", widgets.CommandPaletteOptions{
		Commands: []widgets.PaletteCommand{
			{ID: "save", Title: "Save File", Shortcut: []string{"ctrl", "s"}, Action: func() { ran = true }},
			{ID: "open", Title: "Open Folder", Shortcut: []string{"ctrl", "o"}},
		},
	})
	cp.SetSize(tui.Size{Width: 50, Height: 10})
	cp.Show()
	cp.SetQuery("svf")
	if len(cp.Results()) != 1 || cp.Results()[0].ID != "save" {
		t.Fatalf("expected fuzzy match 'save', got %+v", cp.Results())
	}
	assertFrameSize(t, cp, 50, 10)
	cp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if !ran || cp.IsOpen() {
		t.Fatalf("expected command executed and palette closed")
	}

	tm := widgets.NewToastManager(2, 50*time.Millisecond)
	defer tm.Destroy()
	tm.Info("First")
	tm.Success("Second")
	tm.Warning("Third")
	if len(tm.Toasts()) != 2 {
		t.Fatalf("expected maxToasts=2, got %d", len(tm.Toasts()))
	}
	tv := widgets.NewToastView("tv", tm)
	tv.SetSize(tui.Size{Width: 36, Height: 8})
	assertFrameSize(t, tv, 36, 8)
	tm.Destroy()

	lv := widgets.NewLogViewer("lv", widgets.LogViewerOptions{MinLevel: widgets.LogWarn})
	lv.SetSize(tui.Size{Width: 50, Height: 6})
	lv.AddLog(widgets.LogEntry{Level: widgets.LogDebug, Message: "hidden"})
	lv.AddLog(widgets.LogEntry{Level: widgets.LogError, Message: "boom"})
	if len(lv.FilteredEntries()) != 1 {
		t.Fatalf("expected 1 filtered log entry, got %d", len(lv.FilteredEntries()))
	}
	assertFrameSize(t, lv, 50, 6)

	rendered := 0
	vl := widgets.NewVirtualizedList("vl", widgets.VirtualizedListOptions{
		ItemCount: 100000,
		RenderItem: func(idx, width int, _ bool) string {
			rendered++
			return fmt.Sprintf("Row %d", idx)
		},
	})
	vl.SetSize(tui.Size{Width: 30, Height: 5})
	assertFrameSize(t, vl, 30, 5)
	if rendered != 5 {
		t.Fatalf("expected O(viewport)=5 renders for 100k list, got %d", rendered)
	}
}

func TestViewersMarkdownDiffJSON(t *testing.T) {
	md := widgets.NewMarkdownView("md", widgets.MarkdownViewOptions{
		Title:      "Doc",
		ShowBorder: true,
		Markdown:   "# Title\n\n**bold** and `code`\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n\n```go\nfmt.Println()\n```",
	})
	md.SetSize(tui.Size{Width: 40, Height: 12})
	assertFrameSize(t, md, 40, 12)
	if !strings.Contains(tui.StripANSI(md.Render()), "Title") {
		t.Fatalf("markdown missing heading")
	}

	hunks := widgets.ComputeLineDiff("a\nb\nc\n", "a\nB\nc\nd\n", 2)
	if len(hunks) == 0 {
		t.Fatal("expected non-empty diff hunks")
	}
	dv := widgets.NewDiffView("dv", widgets.DiffViewOptions{
		Title:  "test.txt",
		Before: "a\nb\nc",
		After:  "a\nB\nc\nd",
	})
	dv.SetSize(tui.Size{Width: 50, Height: 10})
	add, rem := dv.Stats()
	if add != 2 || rem != 1 {
		t.Fatalf("diff stats = +%d -%d, want +2 -1", add, rem)
	}
	assertFrameSize(t, dv, 50, 10)
	dv.SetMode(widgets.DiffSplit)
	assertFrameSize(t, dv, 50, 10)

	jv := widgets.NewJSONViewer("jv", widgets.JSONViewerOptions{
		Title:      "data",
		JSONString: `{"alpha":1,"nested":{"beta":true}}`,
	})
	jv.SetSize(tui.Size{Width: 40, Height: 10})
	jv.Focus()
	assertFrameSize(t, jv, 40, 10)
	if !strings.Contains(tui.StripANSI(jv.Render()), "alpha") {
		t.Fatalf("json viewer missing alpha key")
	}
	if err := jv.SetJSON("{bad"); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	assertFrameSize(t, jv, 40, 10)
}
