package widgets_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

func TestWindowAndWindowManager(t *testing.T) {
	w1 := widgets.NewWindow("w1", widgets.WindowOptions{Title: "First", Child: tui.NewText("t1", "Alpha")})
	w2 := widgets.NewWindow("w2", widgets.WindowOptions{Title: "Second", Child: tui.NewText("t2", "Beta")})

	wm := widgets.NewWindowManager("wm")
	wm.SetSize(tui.Size{Width: 60, Height: 16})
	wm.AddWindow(w1)
	wm.AddWindow(w2)
	if wm.FocusedWindow() != w2 {
		t.Fatalf("expected w2 focused")
	}
	wm.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab", Alt: true})
	if wm.FocusedWindow() != w1 {
		t.Fatalf("expected Alt+Tab cycle to w1")
	}
	wm.TileVertical()
	assertFrameSize(t, wm, 60, 16)
	wm.TileHorizontal()
	assertFrameSize(t, wm, 60, 16)
	wm.Cascade()
	assertFrameSize(t, wm, 60, 16)
	w1.Minimize()
	if w1.State() != widgets.WindowMinimized {
		t.Fatalf("expected minimized")
	}
	w1.Restore()
	w2.Maximize(tui.Rect{X: 0, Y: 0, Width: 60, Height: 15})
	assertFrameSize(t, w2, 60, 15)
	wm.CloseFocused()
	if len(wm.Windows()) != 1 {
		t.Fatalf("expected 1 window left after close")
	}
}

func TestAccordionBreadcrumbSidebarDraggable(t *testing.T) {
	acc := widgets.NewAccordion("acc", widgets.AccordionOptions{
		Items: []widgets.AccordionItem{
			{ID: "a", Title: "Section A", Content: "Body A"},
			{ID: "b", Title: "Section B", Content: "Body B"},
		},
	})
	acc.SetSize(tui.Size{Width: 30, Height: 8})
	acc.Focus()
	acc.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if !acc.IsExpanded("a") {
		t.Fatal("expected Section A expanded")
	}
	acc.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	acc.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if acc.IsExpanded("a") || !acc.IsExpanded("b") {
		t.Fatal("expected single-expand mode to switch to B")
	}
	assertFrameSize(t, acc, 30, 8)

	bc := widgets.NewBreadcrumb("bc", widgets.BreadcrumbOptions{
		Items: []widgets.BreadcrumbItem{
			{ID: "1", Label: "Home"},
			{ID: "2", Label: "Projects"},
			{ID: "3", Label: "Emir"},
			{ID: "4", Label: "Widgets"},
		},
	})
	bc.SetSize(tui.Size{Width: 20, Height: 1})
	if !strings.Contains(tui.StripANSI(bc.Render()), "…") {
		t.Fatalf("expected collapsed breadcrumb on narrow width: %q", tui.StripANSI(bc.Render()))
	}
	assertFrameSize(t, bc, 20, 1)

	sb := widgets.NewSidebar("sb", widgets.SidebarOptions{
		Title: "Nav",
		Items: []widgets.SidebarItem{
			{ID: "home", Label: "Home", Badge: "3"},
			{ID: "cfg", Label: "Config"},
		},
	})
	sb.SetSize(tui.Size{Width: 22, Height: 8})
	sb.Focus()
	assertFrameSize(t, sb, 22, 8)
	sb.ToggleCollapse()
	assertFrameSize(t, sb, 22, 8)

	dl := widgets.NewDraggableList("dl", widgets.DraggableListOptions{
		Items: []widgets.DraggableListItem{
			{ID: "1", Text: "One"},
			{ID: "2", Text: "Two"},
			{ID: "3", Text: "Three"},
		},
	})
	dl.SetSize(tui.Size{Width: 30, Height: 5})
	dl.Focus()
	dl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "d", Ctrl: true})
	dl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	dl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if dl.Items()[1].ID != "1" {
		t.Fatalf("expected item 1 moved to index 1, got %+v", dl.Items())
	}
	assertFrameSize(t, dl, 30, 5)
}

func TestVirtualizedTableAndLog(t *testing.T) {
	calls := 0
	vt := widgets.NewVirtualizedTable("vt", widgets.VirtualizedTableOptions{
		Columns: []widgets.TableColumn{
			{Key: "id", Header: "ID", Width: 8},
			{Key: "name", Header: "Name"},
		},
		RowCount: 100000,
		RowAt: func(i int) map[string]any {
			calls++
			return map[string]any{"id": i, "name": fmt.Sprintf("Row %d", i)}
		},
	})
	vt.SetSize(tui.Size{Width: 40, Height: 7}) // 2 header + 5 body rows
	assertFrameSize(t, vt, 40, 7)
	if calls != 5 {
		t.Fatalf("expected O(viewport)=5 RowAt calls, got %d", calls)
	}

	vl := widgets.NewVirtualizedLog("vl", widgets.VirtualizedLogOptions{MaxLines: 100})
	vl.SetSize(tui.Size{Width: 40, Height: 6})
	for i := 0; i < 150; i++ {
		vl.Append(fmt.Sprintf("log line %d", i))
	}
	if vl.Len() != 100 {
		t.Fatalf("expected bounded len 100, got %d", vl.Len())
	}
	vl.SetFilter("14")
	if vl.Len() == 0 {
		t.Fatal("expected matching filtered log lines")
	}
	assertFrameSize(t, vl, 40, 6)
}
