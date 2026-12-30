package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/berkormanli/emir-go/charts"
	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

func main() {
	app := tui.New("emir-dashboard", "0.3.0", "Phase 3 dashboard demo", tui.Options{
		RenderMode: tui.RenderDiff,
		Mouse:      true,
	})

	tabs := widgets.NewTabBar("tabs", widgets.TabBarOptions{
		Tabs: []widgets.Tab{
			{ID: "overview", Label: "Overview"},
			{ID: "docs", Label: "Markdown"},
			{ID: "diff", Label: "Diff"},
			{ID: "json", Label: "JSON"},
			{ID: "logs", Label: "Logs"},
		},
	})

	tree := widgets.NewTree("nav", widgets.TreeOptions{
		Nodes: []*widgets.TreeNode{
			{ID: "svc", Label: "Services", Expanded: true, Children: []*widgets.TreeNode{
				{ID: "api", Label: "api-gateway"},
				{ID: "worker", Label: "worker-pool"},
			}},
			{ID: "infra", Label: "Infrastructure", Expanded: true, Children: []*widgets.TreeNode{
				{ID: "db", Label: "postgres-primary"},
				{ID: "cache", Label: "redis-edge"},
			}},
		},
	})

	bar := charts.NewBarChart("bar", []charts.DataPoint{
		{Label: "Mon", Value: 42},
		{Label: "Tue", Value: 68},
		{Label: "Wed", Value: 54},
		{Label: "Thu", Value: 91},
		{Label: "Fri", Value: 73},
	}, charts.BarChartOptions{
		ChartOptions: charts.ChartOptions{Title: "Throughput (req/s)"},
		Style:        charts.BarUnicode,
	})

	line := charts.NewLineChart("line", []charts.DataPoint{
		{Label: "t1", Value: 12, Series: "p50"},
		{Label: "t2", Value: 18, Series: "p50"},
		{Label: "t3", Value: 15, Series: "p50"},
		{Label: "t4", Value: 21, Series: "p50"},
		{Label: "t1", Value: 34, Series: "p99"},
		{Label: "t2", Value: 42, Series: "p99"},
		{Label: "t3", Value: 38, Series: "p99"},
		{Label: "t4", Value: 49, Series: "p99"},
	}, charts.LineChartOptions{
		ChartOptions: charts.ChartOptions{Title: "Latency (ms)", ShowLegend: true},
	})

	gauge := charts.NewGaugeChart("cpu", charts.GaugeOptions{
		Label: "CPU Usage", Unit: "%", Min: 0, Max: 100, Value: 64,
	})

	spark := charts.NewSparkline("spark", []float64{3, 7, 4, 9, 6, 12, 10, 14, 11}, 32, charts.SparklineOptions{
		Prefix: "RPS ", ShowLast: true,
	})

	overview := tui.NewGrid("overview-grid", tui.GridOptions{
		Columns: "1fr 1fr",
		Rows:    "1fr 4",
		Gap:     1,
	})
	overview.AddGridItem(tui.GridItem{Component: bar, Column: 0, Row: 0})
	overview.AddGridItem(tui.GridItem{Component: line, Column: 1, Row: 0})
	overview.AddGridItem(tui.GridItem{Component: gauge, Column: 0, Row: 1})
	overview.AddGridItem(tui.GridItem{Component: spark, Column: 1, Row: 1})

	md := widgets.NewMarkdownView("md", widgets.MarkdownViewOptions{
		Title:      "README",
		ShowBorder: true,
		Markdown:   "# emir-go v0.3.0\n\nZero-dependency **Markdown**, *Diff*, and `JSON` viewers.\n\n- Tabbed navigation\n- Resizable split panes\n- 8 terminal charts\n\n```go\napp := tui.New(\"dash\", \"0.3.0\", \"demo\")\n```\n",
	})

	diff := widgets.NewDiffView("diff", widgets.DiffViewOptions{
		Title:  "config.yaml",
		Before: "replicas: 2\nlogLevel: info\ncache: false\n",
		After:  "replicas: 4\nlogLevel: debug\ncache: true\n",
	})

	jv := widgets.NewJSONViewer("json", widgets.JSONViewerOptions{
		Title:      "cluster.json",
		JSONString: `{"cluster":"prod-eu","healthy":true,"nodes":[{"id":"n1","cpu":0.64},{"id":"n2","cpu":0.41}]}`,
	})

	logs := widgets.NewLogViewer("logs", widgets.LogViewerOptions{ShowSource: true})
	logs.AddLog(widgets.LogEntry{Timestamp: time.Now(), Level: widgets.LogInfo, Source: "api", Message: "Listening on :8080"})
	logs.AddLog(widgets.LogEntry{Timestamp: time.Now(), Level: widgets.LogWarn, Source: "cache", Message: "High eviction rate"})
	logs.AddLog(widgets.LogEntry{Timestamp: time.Now(), Level: widgets.LogError, Source: "worker", Message: "Job #42 timed out"})

	views := map[string]tui.Component{
		"overview": overview,
		"docs":     md,
		"diff":     diff,
		"json":     jv,
		"logs":     logs,
	}

	split := widgets.NewSplitPane("split", widgets.SplitPaneOptions{
		Orientation: widgets.SplitVertical,
		SplitRatio:  0.24,
		FirstPane:   tree,
		SecondPane:  overview,
	})

	tabs.SetOnChange(func(t widgets.Tab) {
		if v, ok := views[t.ID]; ok {
			split.SetSecondPane(v)
		}
	})

	status := widgets.NewStatusBar("status", widgets.StatusBarOptions{
		Items: []widgets.StatusItem{
			{ID: "mode", Text: "NORMAL", Position: "left", Priority: 10},
			{ID: "hint", Text: "Tab: focus • Ctrl+←/→: resize • q: quit", Position: "center", Priority: 5},
			{ID: "ver", Text: "emir-go v0.3.0", Position: "right", Priority: 8},
		},
	})

	root := tui.NewFlex("root", tui.FlexOptions{
		Direction:  tui.FlexColumn,
		AlignItems: tui.AlignItemsStretch,
	})
	root.AddFlexItem(tui.FlexItem{Component: tabs})
	root.AddFlexItem(tui.FlexItem{Component: split, FlexGrow: 1})
	root.AddFlexItem(tui.FlexItem{Component: status})

	app.OnKey("q", func(tui.InputEvent) bool {
		app.Stop()
		return true
	})

	app.SetRootComponent(root)
	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
