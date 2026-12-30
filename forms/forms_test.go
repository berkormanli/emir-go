package forms_test

import (
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/forms"
	"github.com/berkormanli/emir-go/tui"
)

func assertFrameSize(t *testing.T, c tui.Component, w, h int) {
	t.Helper()
	out := c.Render()
	lines := strings.Split(out, "\n")
	if len(lines) != h {
		t.Fatalf("%s: got %d lines, want %d\n%s", c.ID(), len(lines), h, tui.StripANSI(out))
	}
	for i, l := range lines {
		if got := tui.VisibleLength(l); got != w {
			t.Fatalf("%s: line %d width = %d, want %d (%q)", c.ID(), i, got, w, tui.StripANSI(l))
		}
	}
}

func TestTextAndPasswordInputs(t *testing.T) {
	ti := forms.NewTextInput("name", "Name", forms.TextInputOptions{MaxLength: 5, Required: true})
	ti.HandleInput(tui.InputEvent{Type: tui.EventPaste, Text: "abcdef"})
	if ti.Value() != "abcde" {
		t.Fatalf("expected truncated to MaxLength=5, got %q", ti.Value())
	}
	ti.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "backspace"})
	if ti.Value() != "abcd" {
		t.Fatalf("after backspace = %q, want abcd", ti.Value())
	}

	pw := forms.NewPasswordInput("pass", "Password", forms.PasswordInputOptions{
		DefaultValue: "secret",
		AllowReveal:  true,
	})
	masked := tui.StripANSI(pw.RenderField(20, false)[0])
	if strings.Contains(masked, "secret") {
		t.Fatalf("password should be masked, got %q", masked)
	}
	pw.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "r", Ctrl: true})
	revealed := tui.StripANSI(pw.RenderField(20, false)[0])
	if !strings.Contains(revealed, "secret") {
		t.Fatalf("expected revealed password, got %q", revealed)
	}
}

func TestNumberInputValidationAndStepping(t *testing.T) {
	minVal, maxVal := 1.0, 10.0
	ni := forms.NewNumberInput("count", "Count", forms.NumberInputOptions{
		DefaultValue: 5,
		HasDefault:   true,
		Min:          &minVal,
		Max:          &maxVal,
		Step:         2,
		IntegerOnly:  true,
	})
	ni.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "up"})
	if iv, err := ni.IntValue(); err != nil || iv != 7 {
		t.Fatalf("after up = %d err=%v, want 7", iv, err)
	}
	ni.SetValue(20)
	if ni.Validate().Valid {
		t.Fatal("expected validation failure for 20 > max 10")
	}
}

func TestSelectWantsKeyAndFormSubmit(t *testing.T) {
	sel := forms.NewSelectField("role", "Role", []forms.SelectOption{
		{Label: "User", Value: "user"},
		{Label: "Admin", Value: "admin"},
		{Label: "Guest", Value: "guest"},
	})
	chk := forms.NewCheckboxField("agree", "Agree")
	name := forms.NewTextInput("name", "Name", forms.TextInputOptions{Required: true})

	form := forms.NewForm("f", []forms.Field{name, sel, chk}, forms.FormOptions{
		Title: "Profile",
	})
	form.SetSize(tui.Size{Width: 50, Height: 14})
	form.Focus()

	var submitted forms.FormData
	form.SetOnSubmit(func(d forms.FormData) { submitted = d })

	// Submit fails when required name is empty.
	if form.Submit() {
		t.Fatal("expected submit to fail when required field empty")
	}
	if !strings.Contains(tui.StripANSI(form.Render()), "required") {
		t.Fatalf("expected inline validation error:\n%s", tui.StripANSI(form.Render()))
	}
	assertFrameSize(t, form, 50, 14)

	// Type name, Tab to Select, open dropdown, Down, Enter (must NOT move form focus/submit!).
	form.HandleInput(tui.InputEvent{Type: tui.EventPaste, Text: "Berk"})
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab"})
	if form.FocusedIndex() != 1 {
		t.Fatalf("expected focus on select (1), got %d", form.FocusedIndex())
	}
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if !sel.IsOpen() {
		t.Fatal("expected select dropdown to open")
	}
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "down"})
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	if sel.IsOpen() || sel.Value() != "admin" || form.FocusedIndex() != 1 {
		t.Fatalf("expected admin selected and focus kept on slot 1 (open=%v val=%v focus=%d)", sel.IsOpen(), sel.Value(), form.FocusedIndex())
	}

	// Tab to Checkbox, toggle, Tab to Submit, Enter.
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab"})
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "space"})
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab"})
	form.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})

	if submitted == nil || submitted["name"] != "Berk" || submitted["role"] != "admin" || submitted["agree"] != true {
		t.Fatalf("unexpected submitted data: %+v", submitted)
	}
	assertFrameSize(t, form, 50, 14)
}
