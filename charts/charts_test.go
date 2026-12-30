package charts_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/berkormanli/emir-go/charts"
	"github.com/berkormanli/emir-go/tui"
)

func assertChartFrame(t *testing.T, c tui.Component) {
	t.Helper()
	sz := c.Size()
	out := c.Render()
	lines := strings.Split(out, "\n")
	if len(lines) != sz.Height {
		t.Fatalf("%s: got %d lines, want %d\n%s", c.ID(), len(lines), sz.Height, tui.StripANSI(out))
	}
	for i, l := range lines {
		if got := tui.VisibleLength(l); got != sz.Width {
			t.Fatalf("%s: line %d width = %d, want %d (%q)", c.ID(), i, got, sz.Width, tui.StripANSI(l))
		}
	}
}

func TestAllChartFrameContracts(t *testing.T) {
	spark := charts.NewSparkline("spark", []float64{1, 4, 2, 8, 5, 7}, 24, charts.SparklineOptions{
		Prefix: "CPU ", ShowMin: true, ShowMax: true,
	})
	spark.Push(9, 10)
	assertChartFrame(t, spark)

	barV := charts.NewBarChart("barv", []charts.DataPoint{
		{Label: "Q1", Value: 10}, {Label: "Q2", Value: 25}, {Label: "Q3", Value: 18},
	}, charts.BarChartOptions{ChartOptions: charts.ChartOptions{Title: "Sales"}})
	barV.SetSize(tui.Size{Width: 36, Height: 10})
	assertChartFrame(t, barV)

	barH := charts.NewBarChart("barh", []charts.DataPoint{
		{Label: "API", Value: 80}, {Label: "DB", Value: 45},
	}, charts.BarChartOptions{Orientation: charts.BarHorizontal, ShowValues: true})
	barH.SetSize(tui.Size{Width: 36, Height: 4})
	assertChartFrame(t, barH)

	line := charts.NewLineChart("line", []charts.DataPoint{
		{Label: "1", Value: 10, Series: "A"}, {Label: "2", Value: 30, Series: "A"},
		{Label: "1", Value: 20, Series: "B"}, {Label: "2", Value: 15, Series: "B"},
	}, charts.LineChartOptions{ChartOptions: charts.ChartOptions{Title: "Trend", ShowLegend: true}})
	line.SetSize(tui.Size{Width: 44, Height: 12})
	assertChartFrame(t, line)

	gaugeH := charts.NewGaugeChart("gh", charts.GaugeOptions{Label: "Mem", Unit: "%", Value: 72})
	gaugeH.SetSize(tui.Size{Width: 30, Height: 4})
	assertChartFrame(t, gaugeH)

	gaugeV := charts.NewGaugeChart("gv", charts.GaugeOptions{Label: "CPU", Unit: "%", Value: 35, Orientation: "vertical"})
	gaugeV.SetSize(tui.Size{Width: 12, Height: 8})
	assertChartFrame(t, gaugeV)

	hm := charts.NewHeatmap("hm", [][]float64{{0, 2, 4}, {1, 3, 5}}, charts.HeatmapOptions{
		Title: "Heat", RowLabels: []string{"R1", "R2"}, ShowLegend: true,
	})
	hm.SetSize(tui.Size{Width: 30, Height: 6})
	assertChartFrame(t, hm)

	sc := charts.NewScatterChart("sc", []charts.XYPoint{
		{X: 1, Y: 2, Series: "A"}, {X: 5, Y: 8, Series: "A"}, {X: 3, Y: 4, Series: "B"},
	}, charts.ScatterChartOptions{ChartOptions: charts.ChartOptions{Title: "Scatter"}})
	sc.SetSize(tui.Size{Width: 36, Height: 10})
	assertChartFrame(t, sc)

	sa := charts.NewStackedAreaChart("sa", []charts.StackedAreaSeries{
		{Name: "IO", Values: []float64{2, 4, 3, 5}},
		{Name: "CPU", Values: []float64{3, 2, 4, 3}},
	}, charts.StackedAreaOptions{Title: "Stacked"})
	sa.SetSize(tui.Size{Width: 40, Height: 10})
	assertChartFrame(t, sa)
}

func TestStreamingChartConcurrencyAndASCIIFallback(t *testing.T) {
	sc := charts.NewStreamingChart("stream", charts.StreamingChartOptions{
		Title:     "Live",
		MaxPoints: 20,
	})
	sc.SetSize(tui.Size{Width: 36, Height: 8})

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sc.Push(float64(n))
			_ = sc.Render()
		}(i)
	}
	wg.Wait()

	if len(sc.Values()) != 16 {
		t.Fatalf("expected 16 buffered samples, got %d", len(sc.Values()))
	}
	assertChartFrame(t, sc)

	// Verify ASCII fallback.
	tm := tui.DefaultThemeManager()
	prev := tm.UnicodeEnabled()
	tm.SetUnicodeEnabled(false)
	defer tm.SetUnicodeEnabled(prev)

	sp := charts.NewSparkline("ascii", []float64{1, 5, 9}, 10)
	if strings.ContainsRune(tui.StripANSI(sp.Render()), '█') {
		t.Fatalf("expected ASCII fallback without block glyphs")
	}
	assertChartFrame(t, sp)
}
