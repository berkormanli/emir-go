package forms_test

import (
	"testing"
	"time"

	"github.com/berkormanli/emir-go/forms"
	"github.com/berkormanli/emir-go/tui"
)

func TestDateAndColorPickers(t *testing.T) {
	initDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local)
	dp := forms.NewDatePicker("due", "Due Date", forms.DatePickerOptions{InitialDate: &initDate})
	dp.SetSize(tui.Size{Width: 26, Height: 9})
	dp.Focus()
	dp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"}) // open calendar
	if !dp.IsOpen() {
		t.Fatal("expected calendar open")
	}
	dp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "right"}) // June 16
	dp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"}) // select
	got, ok := dp.SelectedDate()
	if !ok || got.Format("2006-01-02") != "2026-06-16" {
		t.Fatalf("DatePicker = %v %v, want 2026-06-16", got, ok)
	}
	dp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	assertFrameSize(t, dp, 26, 9)

	cp := forms.NewColorPicker("accent", "Accent", forms.ColorPickerOptions{InitialHex: "#FF0000"})
	cp.SetSize(tui.Size{Width: 34, Height: 4})
	cp.Focus()
	if cp.Hex() != "#FF0000" {
		t.Fatalf("Hex = %q, want #FF0000", cp.Hex())
	}
	cp.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "right"})
	if cp.Hex() == "#FF0000" {
		t.Fatal("expected right arrow to change color preset")
	}
	if err := cp.SetHex("invalid"); err == nil {
		t.Fatal("expected error for invalid hex color")
	}
	assertFrameSize(t, cp, 34, 4)
}
