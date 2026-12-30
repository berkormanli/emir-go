# emir-go

Build command-line tools and full-screen terminal apps in Go. The Go port of [emir](https://github.com/berkormanli/emir), keeping the same component-driven mental model, pure `Render() string` contract, and minimal dependencies.

> **Status:** `v0.4.1` — full public component parity with TypeScript `emir v0.4.1` (`cli`, `tui`, `widgets`, `forms`, `charts`, `hybrid`, parity test vectors, `api.json`, benchmarks, and cross-platform CI).

## Install

```bash
go get github.com/berkormanli/emir-go
```

Requires Go 1.26+.

## Packages

Mirrors `emir`'s subpath exports (machine-readable manifest: [`api.json`](api.json), summary: [`capabilities.json`](capabilities.json)):

| Package | Description |
|---|---|
| `github.com/berkormanli/emir-go/cli` | `CLI`, `Command`, `Option`, `Values`, short/long/combined flags, `--` passthrough, generated help & version output |
| `github.com/berkormanli/emir-go/tui` | `TUI`, `TerminalController`, ANSI & grapheme-width helpers (`SliceVisible`), `ScreenBuffer` diff renderer, `InputEvent` parser, `FocusManager`, `ThemeManager`, `Box`, `Flex`, `Grid`, `Text`, `Button`, `KeyHints`, `Spinner`, `ProgressBar`, `TaskList` |
| `github.com/berkormanli/emir-go/widgets` | `Menu`, `Modal`, `Dialog`, `Table`, `ScrollView`, `TabBar`, `StatusBar`, `SplitPane`, `Tree`, `FilePicker`, `CommandPalette`, `ToastManager`/`ToastView`, `LogViewer`, `VirtualizedList`, `VirtualizedTable`, `VirtualizedLog`, `Window`, `WindowManager`, `Accordion`, `Breadcrumb`, `Sidebar`, `DraggableList`, `MarkdownView`, `DiffView`, `JSONViewer` |
| `github.com/berkormanli/emir-go/forms` | `Form`, `TextInput`, `PasswordInput`, `NumberInput`, `SelectField`, `CheckboxField`, `TextArea`, `MultiSelect`, `Autocomplete`, `DatePicker`, `ColorPicker` |
| `github.com/berkormanli/emir-go/charts` | `Sparkline`, `BarChart`, `LineChart`, `GaugeChart`, `Heatmap`, `ScatterChart`, `StackedAreaChart`, `StreamingChart` |
| `github.com/berkormanli/emir-go/hybrid` | `HybridCLI`, concurrency-safe `State` (`GetAs[T]`), `MenuCommand`, `FormCommand`, `TableCommand`, `ProgressCommand`, `WizardCommand`, `ConfirmCommand`, `FileSelectorCommand` |

## Dependencies

- `golang.org/x/term` — cross-platform raw mode, TTY detection, and terminal size
- `github.com/rivo/uniseg` — Unicode grapheme cluster and East Asian / emoji display widths

## Examples

```bash
go run ./examples/cli-demo --help
go run ./examples/cli-demo greet Emir --loud
go run ./examples/tui-demo
go run ./examples/hybrid-demo -i
go run ./examples/dashboard-demo
```

## Testing, Parity & Tooling

```bash
make vet            # go vet ./...
make test           # go test -race -v ./...
make api-surface    # regenerate api.json via cmd/apisurface
make api-check      # verify api.json is up to date
make bench          # run parity/bench_test.go benchmarks
make cross-build    # GOOS=windows GOARCH=amd64 go build ./...
```

Shared cross-language test vectors live in `parity/vectors/*.json` (`cli_cases.json`, `input_cases.json`, `ansi_screen_cases.json`, `layout_cases.json`) and are executed by `parity/parity_test.go`.

## Roadmap

- **Phase 1 (`v0.1.0`)**: `cli` + `tui` runtime + `Box`/`Flex`/`Grid`/`Text`/`Button`/`KeyHints`/`Spinner`/`ProgressBar`
- **Phase 2 (`v0.2.0`)**: `widgets` (core) + `forms` (core) + `hybrid`
- **Phase 3 (`v0.3.0`)**: Advanced widgets, viewers (`MarkdownView`, `DiffView`, `JSONViewer`), advanced form controls, and `charts`
- **Phase 4 (`v0.4.0`)**: Shared cross-language parity test vectors, `cmd/apisurface` + `api.json`, benchmarks, `Makefile`, and GitHub Actions CI

## License

MIT
