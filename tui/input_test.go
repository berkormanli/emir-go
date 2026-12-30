package tui_test

import (
	"testing"

	"github.com/berkormanli/emir-go/tui"
)

func TestParseInputSequenceKeys(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		key  string
		ctrl bool
		alt  bool
		shft bool
	}{
		{"enter", "\r", "enter", false, false, false},
		{"tab", "\t", "tab", false, false, false},
		{"shift+tab", "\x1b[Z", "tab", false, false, true},
		{"up", "\x1b[A", "up", false, false, false},
		{"ss3 down", "\x1bOB", "down", false, false, false},
		{"ctrl+up", "\x1b[1;5A", "up", true, false, false},
		{"ctrl+shift+delete", "\x1b[3;6~", "delete", true, false, true},
		{"ctrl+c", "\x03", "c", true, false, false},
		{"alt+x", "\x1bx", "x", false, true, false},
		{"f5", "\x1b[15~", "f5", false, false, false},
		{"escape", "\x1b", "escape", false, false, false},
		{"upper A", "A", "A", false, false, true},
		{"utf8 rune", "ğ", "ğ", false, false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := tui.ParseInputSequence([]byte(tc.raw))
			if len(res.Rest) != 0 {
				t.Fatalf("unexpected Rest: %q", res.Rest)
			}
			if len(res.Events) != 1 {
				t.Fatalf("got %d events, want 1", len(res.Events))
			}
			ev := res.Events[0]
			if ev.Type != tui.EventKey || ev.Key != tc.key || ev.Ctrl != tc.ctrl || ev.Alt != tc.alt || ev.Shift != tc.shft {
				t.Fatalf("got %+v, want key=%q ctrl=%v alt=%v shift=%v", ev, tc.key, tc.ctrl, tc.alt, tc.shft)
			}
		})
	}
}

func TestParseSplitEscapeAndPaste(t *testing.T) {
	// Split arrow sequence.
	r1 := tui.ParseInputSequence([]byte("\x1b["))
	if len(r1.Events) != 0 || string(r1.Rest) != "\x1b[" {
		t.Fatalf("part1 = %+v", r1)
	}
	r2 := tui.ParseInputSequence(append(r1.Rest, 'C'))
	if len(r2.Events) != 1 || r2.Events[0].Key != "right" || len(r2.Rest) != 0 {
		t.Fatalf("part2 = %+v", r2)
	}

	// Split bracketed paste.
	p1 := tui.ParseInputSequence([]byte("\x1b[200~hello "))
	if len(p1.Events) != 0 || len(p1.Rest) == 0 {
		t.Fatalf("paste part1 = %+v", p1)
	}
	p2 := tui.ParseInputSequence(append(p1.Rest, []byte("world\x1b[201~!")...))
	if len(p2.Events) != 2 {
		t.Fatalf("paste part2 got %d events: %+v", len(p2.Events), p2.Events)
	}
	if p2.Events[0].Type != tui.EventPaste || p2.Events[0].Text != "hello world" {
		t.Fatalf("unexpected paste event: %+v", p2.Events[0])
	}
	if p2.Events[1].Type != tui.EventKey || p2.Events[1].Key != "!" {
		t.Fatalf("unexpected trailing key: %+v", p2.Events[1])
	}
}

func TestParseMouse(t *testing.T) {
	// SGR left click press at (10, 5) 1-based -> (9, 4) 0-based.
	res := tui.ParseInputSequence([]byte("\x1b[<0;10;5M"))
	if len(res.Events) != 1 || res.Events[0].Mouse == nil {
		t.Fatalf("expected mouse event, got %+v", res)
	}
	m := res.Events[0].Mouse
	if m.X != 9 || m.Y != 4 || m.Button != tui.MouseLeft || m.Action != tui.MousePress {
		t.Fatalf("unexpected SGR mouse: %+v", m)
	}

	// SGR release.
	rel := tui.ParseInputSequence([]byte("\x1b[<0;10;5m"))
	if rel.Events[0].Mouse.Action != tui.MouseRelease {
		t.Fatalf("expected release, got %+v", rel.Events[0].Mouse)
	}

	// X10 mouse.
	x10 := tui.ParseInputSequence([]byte{'\x1b', '[', 'M', 32, 33 + 3, 33 + 2})
	if x10.Events[0].Mouse.X != 3 || x10.Events[0].Mouse.Y != 2 || x10.Events[0].Mouse.Button != tui.MouseLeft {
		t.Fatalf("unexpected X10 mouse: %+v", x10.Events[0].Mouse)
	}
}

func TestKeyComboNormalization(t *testing.T) {
	if got := tui.NormalizeKeyCombo("Shift+Ctrl+ArrowUp"); got != "ctrl+shift+up" {
		t.Fatalf("NormalizeKeyCombo = %q, want ctrl+shift+up", got)
	}
	if got := tui.NormalizeKeyCombo("Cmd+Alt+Esc"); got != "ctrl+alt+escape" {
		t.Fatalf("NormalizeKeyCombo = %q, want ctrl+alt+escape", got)
	}
	ev := tui.InputEvent{Type: tui.EventKey, Key: "S", Ctrl: true, Shift: true}
	if got := tui.EventToKeyCombo(ev); got != "ctrl+shift+s" {
		t.Fatalf("EventToKeyCombo = %q, want ctrl+shift+s", got)
	}
}
