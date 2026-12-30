# AGENTS.md

Guidance for AI coding agents working on `emir-go`.

Machine-readable companion: [`capabilities.json`](capabilities.json).

## Package layout

```text
cli/        CLI, Command, Option, Values, flag parsing, help/version output
tui/        TUI runtime, TerminalController, ANSI/width utils, ScreenBuffer,
            InputEvent parser, FocusManager, ThemeManager, layout & primitives
widgets/    Menu, Modal, Dialog, Table, ScrollView, TabBar, StatusBar,
            SplitPane, Tree, FilePicker, CommandPalette, ToastManager/ToastView,
            LogViewer, VirtualizedList, MarkdownView, DiffView, JSONViewer
forms/      Form, Field, TextInput, PasswordInput, NumberInput, SelectField,
            CheckboxField, TextArea, MultiSelect, Autocomplete
charts/     Sparkline, BarChart, LineChart, GaugeChart, Heatmap, ScatterChart,
            StackedAreaChart, StreamingChart
hybrid/     HybridCLI, State (GetAs[T]), MenuCommand, FormCommand, TableCommand,
            ProgressCommand, WizardCommand, ConfirmCommand
examples/   Runnable demos (cli-demo, tui-demo, hybrid-demo, dashboard-demo)
```

Dependency DAG (strictly acyclic):
- `cli` (independent)
- `tui` (independent)
- `widgets` -> `tui`
- `forms` -> `tui`
- `charts` -> `tui`
- `hybrid` -> `cli`, `tui`, `widgets`, `forms`

## Commands

```bash
go vet ./...
go test -race -v ./...
go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

## Design rules

- **Minimal dependencies:** only `golang.org/x/term` and `github.com/rivo/uniseg` (plus `golang.org/x/sys` transitively).
- **Idiomatic Go:** use `Component` interface + embed `BaseComponent`; return `error` instead of calling `os.Exit` or panicking; thread `context.Context` into `cli.Parse`, `hybrid.Parse`, and `tui.Run`.
- **Component size contract:** `Render()` must return **exactly** `Size().Height` lines, each **exactly** `Size().Width` terminal cells wide. Use `FitFrame`, `Fit`, `SliceVisible`, `VisibleLength`, and `Truncate` from `tui/ansi.go`.
- **ASCII fallback:** respect `ThemeManager.UnicodeEnabled()` in new widgets and charts.
- **Race safety:** protect background timers and concurrent streams (`Spinner`, `ProgressBar`, `ToastManager`, `StreamingChart`) with a `sync.Mutex` and provide `Destroy()` where timers exist.
- **Testing without a TTY:** test components directly using `ParseInputSequence([]byte(...))`, `comp.HandleInput(ev)`, and `StripANSI(comp.Render())`, and override `HybridCLI.SetTTYCheck` for interactive dispatch tests.
