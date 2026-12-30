package tui_test

import (
	"testing"

	"github.com/berkormanli/emir-go/tui"
)

func TestFocusTraversalNestedContainers(t *testing.T) {
	label := tui.NewText("label", "Header")
	b1 := tui.NewButton("b1", "One", nil)
	b2 := tui.NewButton("b2", "Two", nil)
	hidden := tui.NewButton("hidden", "Hidden", nil)
	hidden.SetVisible(false)
	disabled := tui.NewButtonWithOptions("disabled", tui.ButtonOptions{Label: "Off", Disabled: true})
	b3 := tui.NewButton("b3", "Three", nil)

	inner := tui.NewFlex("inner", tui.FlexOptions{Direction: tui.FlexRow})
	inner.SetSize(tui.Size{Width: 40, Height: 3})
	inner.AddFlexItem(tui.FlexItem{Component: b1})
	inner.AddFlexItem(tui.FlexItem{Component: hidden})
	inner.AddFlexItem(tui.FlexItem{Component: b2})

	outer := tui.NewFlex("outer", tui.FlexOptions{Direction: tui.FlexColumn})
	outer.SetSize(tui.Size{Width: 40, Height: 10})
	outer.AddFlexItem(tui.FlexItem{Component: label})
	outer.AddFlexItem(tui.FlexItem{Component: inner})
	outer.AddFlexItem(tui.FlexItem{Component: disabled})
	outer.AddFlexItem(tui.FlexItem{Component: b3})

	fm := tui.NewFocusManager()
	fm.SetComponents([]tui.Component{outer})

	first := fm.FocusFirst()
	if first != b1 {
		t.Fatalf("expected b1 focused first, got %v", first)
	}

	// Tab -> b2 -> b3 -> wrap to b1.
	fm.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab"})
	if fm.Focused() != b2 {
		t.Fatalf("expected b2, got %v", fm.Focused())
	}
	fm.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab"})
	if fm.Focused() != b3 {
		t.Fatalf("expected b3, got %v", fm.Focused())
	}
	fm.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab"})
	if fm.Focused() != b1 {
		t.Fatalf("expected wrap to b1, got %v", fm.Focused())
	}
	// Shift+Tab -> wrap back to b3.
	fm.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "tab", Shift: true})
	if fm.Focused() != b3 {
		t.Fatalf("expected Shift+Tab wrap to b3, got %v", fm.Focused())
	}
}

func TestFocusMouseClickAndMarginOffset(t *testing.T) {
	pressed := false
	btn := tui.NewButton("ok", "OK", func() { pressed = true })
	box := tui.NewBox("wrap", tui.BoxOptions{Margin: tui.Insets{Left: 2, Top: 1}})
	box.SetSize(tui.Size{Width: 20, Height: 5})
	box.AddChild(btn)

	fm := tui.NewFocusManager()
	fm.SetComponents([]tui.Component{box})

	// Button is at frame (0,0) + margin (2,1) -> screen (2,1).
	ok := fm.HandleInput(tui.InputEvent{
		Type:  tui.EventMouse,
		Mouse: &tui.MouseEvent{X: 2, Y: 1, Button: tui.MouseLeft, Action: tui.MousePress},
	})
	if !ok || !pressed || fm.Focused() != btn {
		t.Fatalf("expected mouse click to focus and press btn (ok=%v pressed=%v focused=%v)", ok, pressed, fm.Focused())
	}
}
