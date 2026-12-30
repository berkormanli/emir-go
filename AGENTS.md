# AGENTS.md

Guidance for AI coding agents working on `emir-go`.

Machine-readable companion: [`capabilities.json`](capabilities.json).

## Package layout

```text
cli/        CLI, Command, Option, Values, flag parsing, help/version output
tui/        TUI runtime, TerminalController, ANSI/width utils, ScreenBuffer,
            InputEvent parser, FocusManager, ThemeManager, layout & primitives
widgets/    Menu, Modal, Dialog, Table, ScrollView
forms/      Form, Field, TextInput, PasswordInput, NumberInput, SelectField, CheckboxField
hybrid/     HybridCLI, State (GetAs[T]), MenuCommand, FormCommand, TableCommand,
            ProgressCommand, WizardCommand, ConfirmCommand
examples/   Runnable demos (cli-demo, tui-demo, hybrid-demo)
```

Dependency DAG (strictly acyclic):
- `cli` (independent)
- `tui` (independent)
- `widgets` -> `tui`
- `forms` -> `tui`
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
- **Hybrid callbacks:** run `TUICommand` callbacks (`OnSelect`, `OnSubmit`, `OnResult`, `OnComplete`) **after** `app.Run(ctx)` returns so stdout is safe to print to.
- **Race safety:** all `TUI` input/render/resize handlers run serialized on the single `Run` event-loop goroutine. Background timers inside components (`Spinner`, `ProgressBar`) must protect shared state with a `sync.Mutex` and cleanly stop in `Destroy()`.
- **Testing without a TTY:** test components directly using `ParseInputSequence([]byte(...))`, `comp.HandleInput(ev)`, and `StripANSI(comp.Render())`, and override `HybridCLI.SetTTYCheck` for interactive dispatch tests.
