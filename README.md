# emir-go

Build command-line tools and full-screen terminal apps in Go. The Go port of [emir](https://github.com/berkormanli/emir), keeping the same component-driven mental model, pure `Render() string` contract, and minimal dependencies.

> **Status:** Phase 3 (`v0.3.0`) — `cli`, `tui`, `widgets` (including viewers & virtualized list), `forms`, `charts`, and `hybrid`.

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
| `github.com/berkormanli/emir-go/tui` | Phase 1 | `TUI`, `TerminalController`, ANSI & grapheme-width helpers (`SliceVisible`), `ScreenBuffer` diff renderer, `InputEvent` parser, `FocusManager`, `ThemeManager`, `Box`, `Flex`, `Grid`, `Text`, `Button`, `KeyHints`, `Spinner`, `ProgressBar` |
| `github.com/berkormanli/emir-go/widgets` | Phase 2–3 | `Menu`, `Modal`, `Dialog`, `Table`, `ScrollView`, `TabBar`, `StatusBar`, `SplitPane`, `Tree`, `FilePicker`, `CommandPalette`, `ToastManager`/`ToastView`, `LogViewer`, `VirtualizedList`, `MarkdownView`, `DiffView`, `JSONViewer` |
| `github.com/berkormanli/emir-go/forms` | Phase 2–3 | `Form`, `TextInput`, `PasswordInput`, `NumberInput`, `SelectField`, `CheckboxField`, `TextArea`, `MultiSelect`, `Autocomplete` |
| `github.com/berkormanli/emir-go/charts` | Phase 3 | `Sparkline`, `BarChart`, `LineChart`, `GaugeChart`, `Heatmap`, `ScatterChart`, `StackedAreaChart`, `StreamingChart` |
| `github.com/berkormanli/emir-go/hybrid` | Phase 2 | `HybridCLI`, concurrency-safe `State` (`GetAs[T]`), `MenuCommand`, `FormCommand`, `TableCommand`, `ProgressCommand`, `WizardCommand`, `ConfirmCommand` |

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

## Testing

```bash
go vet ./...
go test -race -v ./...
GOOS=windows GOARCH=amd64 go build ./...
```

## Roadmap

- **Phase 1 (`v0.1.0`)**: `cli` + `tui` runtime + `Box`/`Flex`/`Grid`/`Text`/`Button`/`KeyHints`/`Spinner`/`ProgressBar`
- **Phase 2 (`v0.2.0`)**: `widgets` (core) + `forms` (core) + `hybrid`
- **Phase 3 (`v0.3.0`)**: Advanced widgets, viewers (`MarkdownView`, `DiffView`, `JSONViewer`), advanced form controls, and `charts`
- **Phase 4**: Shared cross-language parity test vectors with TypeScript `emir` and generated `api.json`

## License

MIT
