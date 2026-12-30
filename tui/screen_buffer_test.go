package tui_test

import (
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/tui"
)

func TestScreenBufferDiffMinimal(t *testing.T) {
	sb := tui.NewScreenBuffer(10, 4)
	sb.Write(0, 0, "hello", nil)
	first := sb.Diff()
	if first == "" {
		t.Fatal("expected initial diff output")
	}

	// Same frame should emit nothing.
	sb.Clear()
	sb.Write(0, 0, "hello", nil)
	if second := sb.Diff(); second != "" {
		t.Fatalf("expected empty diff for identical frame, got %q", second)
	}

	// Change a single character.
	sb.Clear()
	sb.Write(0, 0, "hallo", nil)
	third := sb.Diff()
	stats := sb.LastStats()
	if stats.ChangedCells != 1 || stats.Runs != 1 {
		t.Fatalf("expected 1 changed cell and 1 run, got %+v", stats)
	}
	if !strings.Contains(third, tui.MoveCursor(2, 1)) {
		t.Fatalf("expected cursor move to (2,1), got %q", third)
	}
}

func TestScreenBufferClipAndWideChars(t *testing.T) {
	sb := tui.NewScreenBuffer(8, 2)
	sb.Write(1, 0, "你好", &tui.Rect{X: 0, Y: 0, Width: 8, Height: 2})
	if c, ok := sb.CellAt(1, 0); !ok || c.Char != "你" {
		t.Fatalf("expected '你' at (1,0), got %+v %v", c, ok)
	}
	if c, ok := sb.CellAt(2, 0); !ok || c.Char != "" {
		t.Fatalf("expected continuation cell at (2,0), got %+v %v", c, ok)
	}
	_ = sb.Diff()

	// Shift '好' right by one column and confirm the diff captures the change.
	sb.Clear()
	sb.Write(1, 0, "你 ", nil)
	sb.Write(4, 0, "好", nil)
	diff := sb.Diff()
	if diff == "" {
		t.Fatal("expected non-empty diff after shifting wide char")
	}
	if !strings.Contains(diff, "好") {
		t.Fatalf("expected shifted wide char in diff, got %q", diff)
	}

	// Test clipping.
	sb.Resize(6, 2)
	sb.Write(0, 0, "ABCDEF", &tui.Rect{X: 1, Y: 0, Width: 3, Height: 1})
	line := sb.Lines()[0]
	if line != " BCD  " {
		t.Fatalf("clipped line = %q, want %q", line, " BCD  ")
	}
}
