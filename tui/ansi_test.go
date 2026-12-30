package tui_test

import (
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/tui"
)

func TestStripANSIAndVisibleLength(t *testing.T) {
	colored := tui.SetForegroundColor(2) + "hello" + tui.Reset()
	if got := tui.StripANSI(colored); got != "hello" {
		t.Fatalf("StripANSI = %q, want %q", got, "hello")
	}
	if got := tui.VisibleLength(colored); got != 5 {
		t.Fatalf("VisibleLength(colored) = %d, want 5", got)
	}
	if got := tui.VisibleLength("你好"); got != 4 {
		t.Fatalf("VisibleLength(CJK) = %d, want 4", got)
	}
	if got := tui.VisibleLength("a👍b"); got != 4 {
		t.Fatalf("VisibleLength(emoji) = %d, want 4", got)
	}
}

func TestTruncatePadFit(t *testing.T) {
	got := tui.Truncate(tui.Bold()+"hello world"+tui.Reset(), 8, "…")
	if w := tui.VisibleLength(got); w != 8 {
		t.Fatalf("Truncate visible width = %d, want 8 (%q)", w, got)
	}
	if !strings.HasSuffix(tui.StripANSI(got), "…") {
		t.Fatalf("Truncate missing ellipsis: %q", tui.StripANSI(got))
	}
	if !strings.HasSuffix(got, tui.Reset()) {
		t.Fatalf("Truncate ANSI string should end with reset")
	}

	cjk := tui.Fit("你好世界", 5)
	if w := tui.VisibleLength(cjk); w != 5 {
		t.Fatalf("Fit CJK width = %d, want 5 (%q)", w, cjk)
	}
	if tui.StripANSI(cjk) != "你好 " {
		t.Fatalf("Fit CJK = %q, want %q", tui.StripANSI(cjk), "你好 ")
	}
}

func TestFitFrameAndWrapText(t *testing.T) {
	frame := tui.FitFrame([]string{"hi", "longer line"}, 5, 3)
	lines := strings.Split(frame, "\n")
	if len(lines) != 3 {
		t.Fatalf("FitFrame lines = %d, want 3", len(lines))
	}
	for i, line := range lines {
		if w := tui.VisibleLength(line); w != 5 {
			t.Fatalf("line %d width = %d, want 5 (%q)", i, w, line)
		}
	}

	wrapped := tui.WrapText("one two three four", 7)
	for i, l := range wrapped {
		if tui.VisibleLength(l) > 7 {
			t.Fatalf("wrapped line %d too wide: %q", i, l)
		}
	}
	if len(wrapped) < 2 {
		t.Fatalf("expected wrapping into multiple lines, got %v", wrapped)
	}

	longWord := tui.WrapText("abcdefghij", 4)
	if len(longWord) != 3 || longWord[0] != "abcd" || longWord[1] != "efgh" || longWord[2] != "ij" {
		t.Fatalf("longWord wrap mismatch: %v", longWord)
	}
}

func TestSliceVisible(t *testing.T) {
	colored := tui.SetForegroundColor(1) + "hello world" + tui.Reset()
	got := tui.SliceVisible(colored, 3, 5)
	if tui.StripANSI(got) != "lo wo" {
		t.Fatalf("SliceVisible(colored, 3, 5) = %q, want %q", tui.StripANSI(got), "lo wo")
	}
	if !strings.HasPrefix(got, tui.SetForegroundColor(1)) || !strings.HasSuffix(got, tui.Reset()) {
		t.Fatalf("SliceVisible should preserve active SGR and reset: %q", got)
	}

	// Wide char split at startCol becomes a leading space.
	wide := tui.SliceVisible("你好世界", 1, 4)
	if tui.VisibleLength(wide) != 4 || wide != " 好 " {
		t.Fatalf("SliceVisible(wide, 1, 4) = %q (w=%d), want %q", wide, tui.VisibleLength(wide), " 好 ")
	}
}
