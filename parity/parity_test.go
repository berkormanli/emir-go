package parity_test

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/cli"
	"github.com/berkormanli/emir-go/forms"
	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

//go:embed vectors/*.json
var vectorFS embed.FS

func readVector(t *testing.T, name string, dst any) {
	t.Helper()
	raw, err := vectorFS.ReadFile("vectors/" + name)
	if err != nil {
		t.Fatalf("read vector %s: %v", name, err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("unmarshal vector %s: %v", name, err)
	}
}

func TestCLIParityVectors(t *testing.T) {
	type cliCase struct {
		Name            string         `json:"name"`
		Strict          bool           `json:"strict"`
		RequireEnv      bool           `json:"requireEnv"`
		Args            []string       `json:"args"`
		WantArgs        []string       `json:"wantArgs"`
		WantOpts        map[string]any `json:"wantOpts"`
		WantTags        []string       `json:"wantTags"`
		WantErrContains string         `json:"wantErrContains"`
	}

	var cases []cliCase
	readVector(t, "cli_cases.json", &cases)

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			app := cli.New("emir", "0.4.0", "Parity", cli.CLIOptions{
				StrictOptions: tc.Strict,
				Stdout:        &out,
				Stderr:        &errBuf,
			})
			app.AddGlobalOption(cli.Option{Short: "q", Long: "quiet", Description: "Quiet"})
			app.AddGlobalOption(cli.Option{Short: "c", Long: "config", Description: "Config", HasValue: true, Default: "default.yaml"})

			var gotArgs []string
			var gotOpts cli.Values
			cmd := cli.NewCommand("build", "Build", func(_ context.Context, args []string, opts cli.Values) error {
				gotArgs = args
				gotOpts = opts
				return nil
			}).
				AddOption(cli.Option{Short: "w", Long: "watch", Description: "Watch"}).
				AddOption(cli.Option{Short: "a", Long: "all", Description: "All"}).
				AddOption(cli.Option{Short: "o", Long: "out", Description: "Out", HasValue: true, Default: "bin"}).
				AddOption(cli.Option{Short: "t", Long: "tag", Description: "Tag", HasValue: true, Multiple: true}).
				AddOption(cli.Option{Long: "cache", Description: "Cache", Default: true})
			if tc.RequireEnv {
				cmd.AddOption(cli.Option{Long: "env", Description: "Env", HasValue: true, Required: true})
			}
			app.AddCommand(cmd)

			err := app.Parse(context.Background(), tc.Args)
			if tc.WantErrContains != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantErrContains) {
					t.Fatalf("expected error containing %q, got %v", tc.WantErrContains, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(gotArgs, tc.WantArgs) {
				t.Fatalf("args = %v, want %v", gotArgs, tc.WantArgs)
			}
			for k, want := range tc.WantOpts {
				switch w := want.(type) {
				case bool:
					if gotOpts.Bool(k) != w {
						t.Fatalf("opt %q = %v, want %v", k, gotOpts.Bool(k), w)
					}
				case string:
					if gotOpts.String(k) != w {
						t.Fatalf("opt %q = %q, want %q", k, gotOpts.String(k), w)
					}
				}
			}
			if len(tc.WantTags) > 0 && !slices.Equal(gotOpts.Strings("tag"), tc.WantTags) {
				t.Fatalf("tags = %v, want %v", gotOpts.Strings("tag"), tc.WantTags)
			}
		})
	}
}

func TestInputParityVectors(t *testing.T) {
	type inputVec struct {
		Keys []struct {
			Name  string `json:"name"`
			Raw   string `json:"raw"`
			Key   string `json:"key"`
			Ctrl  bool   `json:"ctrl"`
			Alt   bool   `json:"alt"`
			Shift bool   `json:"shift"`
		} `json:"keys"`
		Combos []struct {
			Input string `json:"input"`
			Want  string `json:"want"`
		} `json:"combos"`
		Mouse []struct {
			Name   string `json:"name"`
			Raw    string `json:"raw"`
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Button string `json:"button"`
			Action string `json:"action"`
		} `json:"mouse"`
		Paste []struct {
			Name string `json:"name"`
			Raw  string `json:"raw"`
			Text string `json:"text"`
			Rest string `json:"rest"`
		} `json:"paste"`
	}

	var vec inputVec
	readVector(t, "input_cases.json", &vec)

	for _, tc := range vec.Keys {
		t.Run("key/"+tc.Name, func(t *testing.T) {
			res := tui.ParseInputSequence([]byte(tc.Raw))
			if len(res.Events) != 1 || len(res.Rest) != 0 {
				t.Fatalf("unexpected parse result: %+v", res)
			}
			ev := res.Events[0]
			if ev.Key != tc.Key || ev.Ctrl != tc.Ctrl || ev.Alt != tc.Alt || ev.Shift != tc.Shift {
				t.Fatalf("got %+v, want key=%q ctrl=%v alt=%v shift=%v", ev, tc.Key, tc.Ctrl, tc.Alt, tc.Shift)
			}
		})
	}
	for _, tc := range vec.Combos {
		if got := tui.NormalizeKeyCombo(tc.Input); got != tc.Want {
			t.Fatalf("NormalizeKeyCombo(%q) = %q, want %q", tc.Input, got, tc.Want)
		}
	}
	for _, tc := range vec.Mouse {
		t.Run("mouse/"+tc.Name, func(t *testing.T) {
			res := tui.ParseInputSequence([]byte(tc.Raw))
			if len(res.Events) != 1 || res.Events[0].Mouse == nil {
				t.Fatalf("expected mouse event, got %+v", res)
			}
			m := res.Events[0].Mouse
			if m.X != tc.X || m.Y != tc.Y || string(m.Button) != tc.Button || string(m.Action) != tc.Action {
				t.Fatalf("got %+v, want %+v", m, tc)
			}
		})
	}
	for _, tc := range vec.Paste {
		t.Run("paste/"+tc.Name, func(t *testing.T) {
			res := tui.ParseInputSequence([]byte(tc.Raw))
			if string(res.Rest) != tc.Rest {
				t.Fatalf("rest = %q, want %q", string(res.Rest), tc.Rest)
			}
			if tc.Text != "" {
				if len(res.Events) != 1 || res.Events[0].Type != tui.EventPaste || res.Events[0].Text != tc.Text {
					t.Fatalf("unexpected paste events: %+v", res.Events)
				}
			}
		})
	}
}

func TestANSIAndScreenParityVectors(t *testing.T) {
	type ansiVec struct {
		Strip []struct {
			Input string `json:"input"`
			Want  string `json:"want"`
		} `json:"strip"`
		VisibleWidth []struct {
			Input string `json:"input"`
			Want  int    `json:"want"`
		} `json:"visibleWidth"`
		Truncate []struct {
			Input     string `json:"input"`
			MaxWidth  int    `json:"maxWidth"`
			Ellipsis  string `json:"ellipsis"`
			WantPlain string `json:"wantPlain"`
		} `json:"truncate"`
		Fit []struct {
			Input     string `json:"input"`
			Width     int    `json:"width"`
			WantPlain string `json:"wantPlain"`
		} `json:"fit"`
		SliceVisible []struct {
			Input     string `json:"input"`
			Start     int    `json:"start"`
			Width     int    `json:"width"`
			WantPlain string `json:"wantPlain"`
		} `json:"sliceVisible"`
	}

	var vec ansiVec
	readVector(t, "ansi_screen_cases.json", &vec)

	for _, tc := range vec.Strip {
		if got := tui.StripANSI(tc.Input); got != tc.Want {
			t.Fatalf("StripANSI(%q) = %q, want %q", tc.Input, got, tc.Want)
		}
	}
	for _, tc := range vec.VisibleWidth {
		if got := tui.VisibleLength(tc.Input); got != tc.Want {
			t.Fatalf("VisibleLength(%q) = %d, want %d", tc.Input, got, tc.Want)
		}
	}
	for _, tc := range vec.Truncate {
		if got := tui.StripANSI(tui.Truncate(tc.Input, tc.MaxWidth, tc.Ellipsis)); got != tc.WantPlain {
			t.Fatalf("Truncate(%q, %d) = %q, want %q", tc.Input, tc.MaxWidth, got, tc.WantPlain)
		}
	}
	for _, tc := range vec.Fit {
		if got := tui.StripANSI(tui.Fit(tc.Input, tc.Width)); got != tc.WantPlain {
			t.Fatalf("Fit(%q, %d) = %q, want %q", tc.Input, tc.Width, got, tc.WantPlain)
		}
	}
	for _, tc := range vec.SliceVisible {
		if got := tui.StripANSI(tui.SliceVisible(tc.Input, tc.Start, tc.Width)); got != tc.WantPlain {
			t.Fatalf("SliceVisible(%q, %d, %d) = %q, want %q", tc.Input, tc.Start, tc.Width, got, tc.WantPlain)
		}
	}
}

func TestLayoutParityVectors(t *testing.T) {
	type geom struct {
		X      int `json:"x"`
		Y      int `json:"y"`
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	type layoutVec struct {
		Flex []struct {
			Name      string `json:"name"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
			Direction string `json:"direction"`
			Border    bool   `json:"border"`
			Gap       int    `json:"gap"`
			Items     []struct {
				NaturalWidth  int     `json:"naturalWidth"`
				NaturalHeight int     `json:"naturalHeight"`
				Grow          float64 `json:"grow"`
			} `json:"items"`
			Want []geom `json:"want"`
		} `json:"flex"`
		Grid []struct {
			Name      string `json:"name"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
			Columns   string `json:"columns"`
			Rows      string `json:"rows"`
			ColumnGap int    `json:"columnGap"`
			RowGap    int    `json:"rowGap"`
			Items     []struct {
				Col     int `json:"col"`
				Row     int `json:"row"`
				ColSpan int `json:"colSpan"`
				RowSpan int `json:"rowSpan"`
			} `json:"items"`
			Want []geom `json:"want"`
		} `json:"grid"`
	}

	var vec layoutVec
	readVector(t, "layout_cases.json", &vec)

	for _, tc := range vec.Flex {
		t.Run("flex/"+tc.Name, func(t *testing.T) {
			f := tui.NewFlex("f", tui.FlexOptions{
				BoxOptions: tui.BoxOptions{Border: tc.Border},
				Direction:  tui.FlexDirection(tc.Direction),
				Gap:        tc.Gap,
			})
			var children []*tui.Box
			for _, it := range tc.Items {
				c := tui.NewBox("c")
				c.SetSize(tui.Size{Width: it.NaturalWidth, Height: it.NaturalHeight})
				children = append(children, c)
				f.AddFlexItem(tui.FlexItem{Component: c, FlexGrow: it.Grow})
			}
			f.SetSize(tui.Size{Width: tc.Width, Height: tc.Height})
			for i, want := range tc.Want {
				gotP, gotS := children[i].Position(), children[i].Size()
				if gotP.X != want.X || gotP.Y != want.Y || gotS.Width != want.Width || gotS.Height != want.Height {
					t.Fatalf("item %d: got (%d,%d %dx%d), want (%d,%d %dx%d)",
						i, gotP.X, gotP.Y, gotS.Width, gotS.Height, want.X, want.Y, want.Width, want.Height)
				}
			}
		})
	}

	for _, tc := range vec.Grid {
		t.Run("grid/"+tc.Name, func(t *testing.T) {
			g := tui.NewGrid("g", tui.GridOptions{
				Columns:   tc.Columns,
				Rows:      tc.Rows,
				ColumnGap: tc.ColumnGap,
				RowGap:    tc.RowGap,
			})
			var children []*tui.Box
			for _, it := range tc.Items {
				c := tui.NewBox("c")
				children = append(children, c)
				g.AddGridItem(tui.GridItem{
					Component:  c,
					Column:     it.Col,
					Row:        it.Row,
					ColumnSpan: it.ColSpan,
					RowSpan:    it.RowSpan,
				})
			}
			g.SetSize(tui.Size{Width: tc.Width, Height: tc.Height})
			for i, want := range tc.Want {
				gotP, gotS := children[i].Position(), children[i].Size()
				if gotP.X != want.X || gotP.Y != want.Y || gotS.Width != want.Width || gotS.Height != want.Height {
					t.Fatalf("item %d: got (%d,%d %dx%d), want (%d,%d %dx%d)",
						i, gotP.X, gotP.Y, gotS.Width, gotS.Height, want.X, want.Y, want.Width, want.Height)
				}
			}
		})
	}
}

func TestHeadlessEndToEndApp(t *testing.T) {
	tabs := widgets.NewTabBar("tabs", widgets.TabBarOptions{
		Tabs: []widgets.Tab{
			{ID: "form", Label: "Form"},
			{ID: "table", Label: "Table"},
			{ID: "diff", Label: "Diff"},
		},
	})
	form := forms.NewForm("f", []forms.Field{
		forms.NewTextInput("user", "User", forms.TextInputOptions{Required: true}),
	})
	tbl := widgets.NewTable("t", []widgets.TableColumn{{Key: "name", Header: "Name"}}, []map[string]any{
		{"name": "emir-go"},
	})
	diff := widgets.NewDiffView("d", widgets.DiffViewOptions{Before: "v0.3\n", After: "v0.4\n"})

	split := widgets.NewSplitPane("split", widgets.SplitPaneOptions{
		FirstPane:  form,
		SecondPane: tbl,
	})
	root := tui.NewFlex("root", tui.FlexOptions{Direction: tui.FlexColumn})
	root.AddFlexItem(tui.FlexItem{Component: tabs})
	root.AddFlexItem(tui.FlexItem{Component: split, FlexGrow: 1})

	app := tui.New("e2e", "0.4.0", "headless e2e")
	app.SetRootComponent(root)
	frame1 := tui.StripANSI(app.RenderFrame())
	if !strings.Contains(frame1, "Form") || !strings.Contains(frame1, "emir-go") {
		t.Fatalf("initial frame missing expected content:\n%s", frame1)
	}

	// Simulate raw keyboard input through ParseInputSequence -> FocusManager.
	fm := app.FocusManager()
	for _, ev := range tui.ParseInputSequence([]byte("\x1b[C")).Events { // right arrow switches tab
		fm.HandleInput(ev)
	}
	if tabs.ActiveID() != "table" {
		t.Fatalf("expected active tab 'table', got %q", tabs.ActiveID())
	}

	// Verify diff view renders cleanly inside SplitPane.
	split.SetSecondPane(diff)
	sb := tui.NewScreenBuffer(80, 24)
	sb.Write(0, 0, app.RenderFrame(), nil)
	if sb.Diff() == "" {
		t.Fatal("expected initial ScreenBuffer diff")
	}
	sb.Clear()
	sb.Write(0, 0, app.RenderFrame(), nil)
	if d := sb.Diff(); d != "" {
		t.Fatalf("expected empty diff for unchanged frame, got %d bytes", len(d))
	}
}
