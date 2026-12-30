package tui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/berkormanli/emir-go/tui"
)

func assertFrameSize(t *testing.T, c tui.Component) {
	t.Helper()
	want := c.Size()
	out := c.Render()
	lines := strings.Split(out, "\n")
	if want.Height == 0 {
		if out != "" {
			t.Fatalf("%s: expected empty output for height 0, got %q", c.ID(), out)
		}
		return
	}
	if len(lines) != want.Height {
		t.Fatalf("%s: got %d lines, want %d\n%s", c.ID(), len(lines), want.Height, tui.StripANSI(out))
	}
	for i, line := range lines {
		if gotW := tui.VisibleLength(line); gotW != want.Width {
			t.Fatalf("%s: line %d width = %d, want %d (%q)", c.ID(), i, gotW, want.Width, tui.StripANSI(line))
		}
	}
}

func TestComponentSizeContracts(t *testing.T) {
	components := []tui.Component{
		tui.NewBox("box", tui.BoxOptions{Border: true, Title: "Title", Content: "Hello world from emir-go", Padding: tui.InsetsAll(1)}),
		tui.NewTextWithOptions("text", tui.TextOptions{Text: "Line one and line two", Align: tui.TextAlignCenter, Bold: true}),
		tui.NewButtonWithOptions("btn", tui.ButtonOptions{Label: "Save", Border: true, Variant: tui.ButtonPrimary, Shortcut: "s"}),
		tui.NewKeyHints("hints", tui.KeyHintsOptions{Hints: []tui.KeyHint{{Key: "q", Label: "Quit"}, {Key: "Enter", Label: "Open"}}}),
		tui.NewSpinner("spin", tui.SpinnerOptions{Label: "Loading", Style: tui.SpinnerDots}),
		tui.NewProgressBar("pb", tui.ProgressBarOptions{Label: "Upload", Width: 30, ShowValue: true}),
	}

	for _, c := range components {
		c.SetSize(tui.Size{Width: 24, Height: 5})
		assertFrameSize(t, c)
		c.SetSize(tui.Size{Width: 10, Height: 1})
		assertFrameSize(t, c)
	}
}

func TestBoxDirtyPropagationAndFlexResize(t *testing.T) {
	child := tui.NewText("child", "a")
	child.SetSize(tui.Size{Width: 5, Height: 1})
	flex := tui.NewFlex("flex", tui.FlexOptions{
		BoxOptions: tui.BoxOptions{Border: true},
		Direction:  tui.FlexRow,
		Gap:        2,
	})
	other := tui.NewText("other", "b")
	other.SetSize(tui.Size{Width: 5, Height: 1})
	flex.AddFlexItem(tui.FlexItem{Component: child, FlexGrow: 1})
	flex.AddFlexItem(tui.FlexItem{Component: other, FlexGrow: 1})
	flex.SetSize(tui.Size{Width: 24, Height: 5})

	// Border takes 2 cols -> inner 22 -> gap 2 -> 20 / 2 = 10 each.
	if child.Size().Width != 10 || other.Size().Width != 10 {
		t.Fatalf("unexpected flex widths: child=%d other=%d", child.Size().Width, other.Size().Width)
	}
	if other.Position().X != 1+10+2 {
		t.Fatalf("unexpected other.X = %d, want 13", other.Position().X)
	}

	assertFrameSize(t, flex)
	if flex.IsDirty() {
		t.Fatal("expected clean flex after render")
	}
	child.SetText("updated")
	if !flex.IsDirty() {
		t.Fatal("expected flex to report dirty when child changes")
	}
}

func TestGridTrackLayout(t *testing.T) {
	g := tui.NewGrid("grid", tui.GridOptions{
		Columns:   "10 1fr 2fr",
		Rows:      "2 1fr",
		ColumnGap: 1,
		RowGap:    1,
	})
	g.SetSize(tui.Size{Width: 42, Height: 7}) // col usable: 42-2=40 -> 10, 10, 20; row usable: 7-1=6 -> 2, 4

	a := tui.NewText("a", "A")
	b := tui.NewText("b", "B")
	c := tui.NewText("c", "C")
	g.AddGridItem(tui.GridItem{Component: a, Column: 0, Row: 0, ColumnSpan: 1, RowSpan: 1})
	g.AddGridItem(tui.GridItem{Component: b, Column: 1, Row: 0, ColumnSpan: 1, RowSpan: 1})
	g.AddGridItem(tui.GridItem{Component: c, Column: 2, Row: 1, ColumnSpan: 1, RowSpan: 1})

	if a.Size() != (tui.Size{Width: 10, Height: 2}) {
		t.Fatalf("a size = %+v, want 10x2", a.Size())
	}
	if b.Size() != (tui.Size{Width: 10, Height: 2}) || b.Position() != (tui.Position{X: 11, Y: 0}) {
		t.Fatalf("b = pos %+v size %+v", b.Position(), b.Size())
	}
	if c.Size() != (tui.Size{Width: 20, Height: 4}) || c.Position() != (tui.Position{X: 22, Y: 3}) {
		t.Fatalf("c = pos %+v size %+v", c.Position(), c.Size())
	}
	assertFrameSize(t, g)
}

func TestButtonActivationAndDisabled(t *testing.T) {
	count := 0
	btn := tui.NewButton("go", "Go", func() { count++ })
	btn.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"})
	btn.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "space"})
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	btn.SetDisabled(true)
	if btn.Focusable() {
		t.Fatal("disabled button must not be focusable")
	}
	if btn.HandleInput(tui.InputEvent{Type: tui.EventKey, Key: "enter"}) || count != 2 {
		t.Fatal("disabled button must ignore input")
	}
}

func TestKeyHintsPriorityDropping(t *testing.T) {
	kh := tui.NewKeyHints("kh", tui.KeyHintsOptions{
		Hints: []tui.KeyHint{
			{Key: "q", Label: "Quit", Priority: 10},
			{Key: "s", Label: "Save", Priority: 1},
			{Key: "h", Label: "Help", Priority: 5},
		},
		Separator: " | ",
	})
	kh.SetSize(tui.Size{Width: 18, Height: 1})
	plain := tui.StripANSI(kh.Render())
	if !strings.Contains(plain, "Quit") || strings.Contains(plain, "Save") {
		t.Fatalf("expected high-priority Quit kept and low-priority Save dropped, got %q", plain)
	}
}

func TestSpinnerAndProgressBarLifecycle(t *testing.T) {
	ticks := make(chan struct{}, 10)
	sp := tui.NewSpinner("sp", tui.SpinnerOptions{
		Label:    "Working",
		Interval: 20 * time.Millisecond,
		AutoStart: true,
		OnTick: func() {
			select {
			case ticks <- struct{}{}:
			default:
			}
		},
	})
	select {
	case <-ticks:
	case <-time.After(500 * time.Millisecond):
		sp.Destroy()
		t.Fatal("spinner did not tick in time")
	}
	sp.Succeed("Done")
	if sp.Status() != tui.SpinnerSuccess {
		t.Fatalf("status = %s, want success", sp.Status())
	}
	if !strings.Contains(tui.StripANSI(sp.Render()), "Done") {
		t.Fatalf("expected Done in spinner output")
	}
	sp.Destroy()

	pb := tui.NewProgressBar("pb", tui.ProgressBarOptions{Total: 100, Width: 20})
	pb.SetProgress(50)
	pb.Increment(25)
	if pb.Progress() != 75 {
		t.Fatalf("progress = %v, want 75", pb.Progress())
	}
	if !strings.Contains(tui.StripANSI(pb.Render()), "75%") {
		t.Fatalf("expected 75%% in progress bar, got %q", tui.StripANSI(pb.Render()))
	}

	ind := tui.NewProgressBar("ind", tui.ProgressBarOptions{Indeterminate: true, Width: 20, AnimationSpeed: 20 * time.Millisecond})
	assertFrameSize(t, ind)
	ind.Destroy()
}

func TestTUIRenderFrameHeadless(t *testing.T) {
	app := tui.New("headless", "0.1.0", "test")
	box := tui.NewBox("root", tui.BoxOptions{Border: true, Title: "Hello", Content: "Inside box"})
	app.SetRootComponent(box)
	frame := tui.StripANSI(app.RenderFrame())
	if !strings.Contains(frame, "Hello") || !strings.Contains(frame, "Inside box") {
		t.Fatalf("RenderFrame missing expected text:\n%s", frame)
	}
}
