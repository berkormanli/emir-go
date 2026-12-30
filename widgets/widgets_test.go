package widgets_test

import (
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

func assertFrameSize(t *testing.T, c tui.Component, w, h int) {
	t.Helper()
	out := c.Render()
	lines := strings.Split(out, "\n")
	if h == 0 {
		if out != "" {
			t.Fatalf("%s: expected empty output for height 0", c.ID())
		}
		return
	}
	if len(lines) != h {
		t.Fatalf("%s: got %d lines, want %d\n%s", c.ID(), len(lines), h, tui.StripANSI(out))
	}
	for i, line := range lines {
		if gotW := tui.VisibleLength(line); gotW != w {
			t.Fatalf("%s: line %d width = %d, want %d (%q)", c.ID(), i, gotW, w, tui.StripANSI(line))
		}
	}
}

func TestMenuNavigationSubmenusAndShortcuts(t *testing.T) {
	var selected string
	cancelled := false
	items := []widgets.MenuItem{
		{ID: "sep", Separator: true},
		{ID: "open", Label: "Open", Shortcut: "o"},
		{ID: "off", Label: "Disabled", Disabled: true},
		{ID: "more", Label: "More", SubItems: []widgets.MenuItem{
			{ID: "deep", Label: "Deep Item"},
		}},
	}
	m := widgets.NewMenu("m", items, widgets.MenuOptions{Title: "Main"})
	m.SetOnSelect(func(it widgets.MenuItem) { selected = it.ID })
	m.SetOnCancel(func() { cancelled = true })
	m.SetSize(tui.Size{Width: 32, Height: 8})
	m.Focus()

	// Separator skipped automatically -> Open selected.
	if m.SelectedItem() == nil || m.SelectedItem().ID != "open" {
		t.Fatalf("expected open selected initially, got %+v", m.SelectedItem())
	}
	// Down skips disabled item -> More.
	m.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	if m.SelectedItem().ID != "more" {
		t.Fatalf("expected more, got %+v", m.SelectedItem())
	}
	// Enter enters submenu.
	m.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if m.Depth() != 1 || m.SelectedItem().ID != "deep" {
		t.Fatalf("expected submenu depth 1 and deep selected, got depth=%d item=%+v", m.Depth(), m.SelectedItem())
	}
	if !strings.Contains(tui.StripANSI(m.Render()), "More") {
		t.Fatalf("expected breadcrumb in menu render:\n%s", tui.StripANSI(m.Render()))
	}
	assertFrameSize(t, m, 32, 8)

	// Escape goes back from submenu without cancelling.
	m.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "escape"})
	if m.Depth() != 0 || cancelled {
		t.Fatalf("expected back at root without cancel, depth=%d cancelled=%v", m.Depth(), cancelled)
	}
	// Shortcut selects leaf directly.
	m.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "o"})
	if selected != "open" {
		t.Fatalf("expected shortcut to select open, got %q", selected)
	}
	// Escape at root cancels.
	m.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "escape"})
	if !cancelled {
		t.Fatal("expected cancel on escape at root")
	}
}

func TestModalBackdropAndDismissal(t *testing.T) {
	closed := false
	modal := widgets.NewModal("mdl", widgets.ModalOptions{
		Title:                "Info",
		CloseOnBackdropClick: true,
	})
	modal.SetContent("Hello modal body")
	modal.SetSize(tui.Size{Width: 30, Height: 8})
	modal.UpdateScreenSize(tui.Size{Width: 60, Height: 20})
	modal.SetOnClose(func() { closed = true })
	modal.Show()

	assertFrameSize(t, modal, 60, 20)
	if modal.RenderOrigin() != (tui.Position{X: 0, Y: 0}) {
		t.Fatalf("expected backdrop RenderOrigin (0,0), got %+v", modal.RenderOrigin())
	}

	// Click outside centered modal panel closes it.
	modal.HandleInput(tui.InputEvent{
		Type:  tui.EventMouse,
		Mouse: &tui.MouseEvent{X: 0, Y: 0, Button: tui.MouseLeft, Action: tui.MousePress},
	})
	if modal.IsOpen() || !closed {
		t.Fatalf("expected modal closed on backdrop click (open=%v closed=%v)", modal.IsOpen(), closed)
	}
}

func TestDialogPromptValidationAndButtons(t *testing.T) {
	var res *widgets.DialogResult
	dlg := widgets.NewDialog("dlg", widgets.DialogOptions{
		ModalOptions: widgets.ModalOptions{
			Title:        "Rename",
			ShowBackdrop: tui.BoolPtr(false),
		},
		Type:          widgets.DialogPrompt,
		Message:       "Enter a name:",
		ButtonsPreset: widgets.ButtonsOKCancel,
		InputValidation: func(v string) string {
			if len(strings.TrimSpace(v)) < 3 {
				return "Too short"
			}
			return ""
		},
		OnResult: func(r widgets.DialogResult) { res = &r },
	})
	dlg.Show()

	// Enter with empty input triggers validation error and stays open.
	dlg.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if !dlg.IsOpen() || !strings.Contains(tui.StripANSI(dlg.Render()), "Too short") {
		t.Fatalf("expected validation error keeping dialog open:\n%s", tui.StripANSI(dlg.Render()))
	}
	sz := dlg.Size()
	assertFrameSize(t, dlg, sz.Width, sz.Height)

	// Type valid input and submit.
	dlg.HandleInput(tui.InputEvent{Type: tui.EventPaste, Text: "emir"})
	dlg.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if dlg.IsOpen() || res == nil || res.ButtonID != "ok" || res.InputValue != "emir" {
		t.Fatalf("unexpected dialog result: open=%v res=%+v", dlg.IsOpen(), res)
	}
}

func TestTableSortingSelectionAndSize(t *testing.T) {
	cols := []widgets.TableColumn{
		{Key: "name", Header: "Name"},
		{Key: "score", Header: "Score", Align: tui.TextAlignRight},
	}
	rows := []map[string]any{
		{"name": "Bravo", "score": 20},
		{"name": "Alpha", "score": 30},
		{"name": "Charlie", "score": 10},
	}
	tbl := widgets.NewTable("tbl", cols, rows, widgets.TableOptions{
		Selectable:  true,
		MultiSelect: true,
	})
	tbl.SetSize(tui.Size{Width: 36, Height: 8})
	tbl.Focus()

	var picked map[string]any
	tbl.SetOnSelect(func(r map[string]any, _ int) { picked = r })

	tbl.SortBy("score", widgets.SortDesc)
	if tbl.Rows()[0]["name"] != "Alpha" {
		t.Fatalf("expected Alpha first sorted by score desc, got %v", tbl.Rows()[0]["name"])
	}
	tbl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "space"})
	tbl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	tbl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "space"})
	if len(tbl.SelectedRows()) != 2 {
		t.Fatalf("expected 2 selected rows, got %v", tbl.SelectedRows())
	}
	tbl.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if picked["name"] != "Bravo" {
		t.Fatalf("expected Bravo picked, got %v", picked)
	}
	assertFrameSize(t, tbl, 36, 8)
}

func TestScrollViewScrollingAndSize(t *testing.T) {
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "Line number with some extra horizontal text 0123456789"
	}
	sv := widgets.NewScrollView("sv", widgets.ScrollViewOptions{
		Title:      "Logs",
		Lines:      lines,
		ShowBorder: true,
		ScrollStep: 2,
	})
	sv.SetSize(tui.Size{Width: 30, Height: 8})
	assertFrameSize(t, sv, 30, 8)

	sv.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	sv.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "right"})
	if off := sv.ScrollOffset(); off.Y != 2 || off.X != 2 {
		t.Fatalf("unexpected scroll offset: %+v", off)
	}
	sv.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "end"})
	if off := sv.ScrollOffset(); off.Y != 14 {
		t.Fatalf("expected max scrollY=14, got %d", off.Y)
	}
	sv.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "home"})
	if off := sv.ScrollOffset(); off.Y != 0 {
		t.Fatalf("expected scrollY=0, got %d", off.Y)
	}
	assertFrameSize(t, sv, 30, 8)
}
