package forms_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/forms"
	"github.com/berkormanli/emir-go/tui"
)

func TestTextAreaMultiSelectAndAutocomplete(t *testing.T) {
	ta := forms.NewTextArea("notes", "Notes", forms.TextAreaOptions{
		ShowLineNumbers: true,
		Height:          4,
	})
	ta.SetSize(tui.Size{Width: 30, Height: 4})
	ta.Focus()
	ta.HandleInput(tui.InputEvent{Type: tui.EventPaste, Text: "line1"})
	ta.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	ta.HandleInput(tui.InputEvent{Type: tui.EventPaste, Text: "line2"})
	if ta.Value() != "line1\nline2" {
		t.Fatalf("TextArea value = %q, want %q", ta.Value(), "line1\nline2")
	}
	assertFrameSize(t, ta, 30, 4)

	ms := forms.NewMultiSelect("tags", "Tags", []forms.SelectOption{
		{Label: "Go", Value: "go"},
		{Label: "TS", Value: "ts"},
		{Label: "Rust", Value: "rust"},
	})
	ms.SetSize(tui.Size{Width: 25, Height: 3})
	ms.Focus()
	ms.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "space"})
	ms.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	ms.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	ms.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "space"})
	if !slices.Equal(ms.SelectedIndices(), []int{0, 2}) {
		t.Fatalf("SelectedIndices = %v, want [0 2]", ms.SelectedIndices())
	}
	assertFrameSize(t, ms, 25, 3)

	ac := forms.NewAutocomplete("lang", "Lang", []string{"Golang", "TypeScript", "GraphQL"})
	ac.SetSize(tui.Size{Width: 30, Height: 5})
	ac.Focus()
	ac.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "g"})
	if !ac.IsOpen() || len(ac.Matches()) != 2 {
		t.Fatalf("expected 2 matches for 'g', got open=%v matches=%v", ac.IsOpen(), ac.Matches())
	}
	ac.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	ac.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if ac.IsOpen() || ac.Value() != "GraphQL" {
		t.Fatalf("expected GraphQL accepted, got open=%v val=%q", ac.IsOpen(), ac.Value())
	}
	assertFrameSize(t, ac, 30, 5)

	// Confirm all three work inside Form.
	f := forms.NewForm("adv", []forms.Field{ta, ms, ac})
	f.SetSize(tui.Size{Width: 50, Height: 18})
	if !strings.Contains(tui.StripANSI(f.Render()), "line1") {
		t.Fatalf("expected form to render TextArea content")
	}
	assertFrameSize(t, f, 50, 18)
}
