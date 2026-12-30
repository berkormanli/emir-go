package parity_test

import (
	"fmt"
	"testing"

	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

func BenchmarkScreenBufferDiffUnchanged(b *testing.B) {
	sb := tui.NewScreenBuffer(80, 24)
	row := tui.SetForegroundColor(2) + "Benchmark line content for ScreenBuffer diff testing 0123456789ABCDEF" + tui.Reset()
	for y := 0; y < 24; y++ {
		sb.Write(0, y, row, nil)
	}
	_ = sb.Diff()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sb.Clear()
		for y := 0; y < 24; y++ {
			sb.Write(0, y, row, nil)
		}
		_ = sb.Diff()
	}
}

func BenchmarkScreenBufferDiffSingleCell(b *testing.B) {
	sb := tui.NewScreenBuffer(80, 24)
	row := "Benchmark line content for ScreenBuffer diff testing 0123456789ABCDEF"
	for y := 0; y < 24; y++ {
		sb.Write(0, y, row, nil)
	}
	_ = sb.Diff()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sb.Clear()
		for y := 0; y < 24; y++ {
			sb.Write(0, y, row, nil)
		}
		ch := "X"
		if i%2 == 0 {
			ch = "Y"
		}
		sb.Write(10, 12, ch, nil)
		_ = sb.Diff()
	}
}

func BenchmarkParseInputSequence(b *testing.B) {
	raw := []byte("hello\x1b[A\x1b[1;5C\x1b[<0;12;6M\x1b[200~pasted text\x1b[201~\r")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tui.ParseInputSequence(raw)
	}
}

func BenchmarkVirtualizedList100kRender(b *testing.B) {
	vl := widgets.NewVirtualizedList("bench-vl", widgets.VirtualizedListOptions{
		ItemCount: 100000,
		RenderItem: func(idx, width int, _ bool) string {
			return fmt.Sprintf("Item #%06d — sample row payload", idx)
		},
	})
	vl.SetSize(tui.Size{Width: 80, Height: 24})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		vl.SelectIndex((i * 17) % 100000)
		_ = vl.Render()
	}
}

func BenchmarkFlexLayout(b *testing.B) {
	root := tui.NewFlex("root", tui.FlexOptions{
		BoxOptions: tui.BoxOptions{Border: true},
		Direction:  tui.FlexColumn,
		Gap:        1,
	})
	for i := 0; i < 4; i++ {
		row := tui.NewFlex("row", tui.FlexOptions{Direction: tui.FlexRow, Gap: 1})
		for j := 0; j < 4; j++ {
			row.AddFlexItem(tui.FlexItem{Component: tui.NewBox("cell"), FlexGrow: 1})
		}
		root.AddFlexItem(tui.FlexItem{Component: row, FlexGrow: 1})
	}
	root.SetSize(tui.Size{Width: 120, Height: 40})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		root.SetSize(tui.Size{Width: 120 - (i % 10), Height: 40})
	}
}
