# emir-go

Build command-line tools and full-screen terminal apps in Go. The Go port of [emir](https://github.com/berkormanli/emir), keeping the same component-driven mental model, pure `Render() string` contract, and minimal dependencies.

> **Status:** Phase 1 (`v0.1.0` foundation) — `cli` and `tui` core runtime + layout & primitive components.

## Install

```bash
go get github.com/berkormanli/emir-go
```

Requires Go 1.26+.

## Packages

Mirrors `emir`'s subpath exports:

| Package | Status | Description |
|---|---|---|
| `github.com/berkormanli/emir-go/cli` | Phase 1 | `CLI`, `Command`, `Option`, `Values`, short/long/combined flags, `--` passthrough, generated help & version output |
| `github.com/berkormanli/emir-go/tui` | Phase 1 | `TUI`, `TerminalController`, ANSI & grapheme-width helpers, `ScreenBuffer` diff renderer, `InputEvent` parser, `FocusManager`, `ThemeManager`, `Box`, `Flex`, `Grid`, `Text`, `Button`, `KeyHints`, `Spinner`, `ProgressBar` |
| `forms` | Planned (Phase 2) | `Form`, `TextInput`, `PasswordInput`, `NumberInput`, `SelectField`, `CheckboxField` |
| `widgets` | Planned (Phase 2–3) | `Menu`, `Dialog`, `Modal`, `Table`, `ScrollView`, `CommandPalette`, `Tree`, `FilePicker`, viewers |
| `hybrid` | Planned (Phase 2) | `HybridCLI` + interactive command modes with shared state and non-TTY fallback |
| `charts` | Planned (Phase 3) | `BarChart`, `LineChart`, `Sparkline`, `GaugeChart`, `Heatmap`, `ScatterChart` |

## Dependencies

- `golang.org/x/term` — cross-platform raw mode, TTY detection, and terminal size
- `github.com/rivo/uniseg` — Unicode grapheme cluster and East Asian / emoji display widths

## Quickstart

### CLI

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/berkormanli/emir-go/cli"
)

func main() {
	app := cli.New("mytool", "0.1.0", "Example CLI tool")
	greet := cli.NewCommand("greet", "Say hello", func(ctx context.Context, args []string, opts cli.Values) error {
		name := "world"
		if len(args) > 0 {
			name = args[0]
		}
		fmt.Printf("Hello, %s!\n", name)
		return nil
	}).AddOption(cli.Option{Short: "l", Long: "loud", Description: "Uppercase output"})
	app.AddCommand(greet)

	if err := app.Parse(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

### TUI

```go
app := tui.New("demo", "0.1.0", "Interactive TUI", tui.Options{
	RenderMode: tui.RenderDiff,
})
root := tui.NewFlex("root", tui.FlexOptions{
	BoxOptions: tui.BoxOptions{Border: true, Title: "emir-go", Padding: tui.InsetsAll(1)},
	Direction:  tui.FlexColumn,
	Gap:        1,
})
root.AddFlexItem(tui.FlexItem{Component: tui.NewText("hello", "Hello from emir-go!")})
app.SetRootComponent(root)

if err := app.Run(context.Background()); err != nil {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
```

## Examples

```bash
go run ./examples/cli-demo --help
go run ./examples/cli-demo greet Emir --loud
go run ./examples/tui-demo
```

## Testing

```bash
go vet ./...
go test -race -v ./...
```

## Roadmap

- **Phase 1 (`v0.1.0`)**: `cli` + `tui` runtime + `Box`/`Flex`/`Grid`/`Text`/`Button`/`KeyHints`/`Spinner`/`ProgressBar`
- **Phase 2 (`v0.2.0`)**: `hybrid` + `Menu`, `Dialog`, `Modal`, `Table`, `ScrollView`, `Form`, core form fields
- **Phase 3 (`v0.3.0`)**: Advanced widgets, viewers (`MarkdownView`, `DiffView`, `JsonViewer`), and `charts`
- **Phase 4**: Shared cross-language parity test vectors with TypeScript `emir` and generated `api.json`

## License

MIT
