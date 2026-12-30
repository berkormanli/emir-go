# AGENTS.md

Guidance for AI coding agents working on `emir-go`.

Machine-readable companion: [`capabilities.json`](capabilities.json).

## Package layout

```text
cli/        CLI, Command, Option, Values, flag parsing, help/version output
tui/        TUI runtime, TerminalController, ANSI/width utils, ScreenBuffer,
            InputEvent parser, FocusManager, ThemeManager, layout & primitives
examples/   Runnable demos (cli-demo, tui-demo)
```

## Commands

```bash
go vet ./...
go test -race -v ./...
go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

## Design rules

- **Minimal dependencies:** only `golang.org/x/term` and `github.com/rivo/uniseg` (plus `golang.org/x/sys` transitively).
- **Idiomatic Go:** use `Component` interface + embed `BaseComponent`; return `error` instead of calling `os.Exit` or panicking; thread `context.Context` into `cli.Parse` and `tui.Run`.
- **Component size contract:** `Render()` must return **exactly** `Size().Height` lines, each **exactly** `Size().Width` terminal cells wide. Use `FitFrame`, `Fit`, `VisibleLength`, and `Truncate` from `tui/ansi.go`.
- **Recursive dirty tracking:** container components (`Box`, `Flex`, `Grid`) must report `IsDirty() == true` when any visible child is dirty, and must invoke their `layoutFn` hook when resized via `SetSize`.
- **Race safety:** all `TUI` input/render/resize handlers run serialized on the single `Run` event-loop goroutine. Background timers inside components (`Spinner`, `ProgressBar`) must protect shared state with a `sync.Mutex` and cleanly stop in `Destroy()`.
- **Terminal restoration:** every change to raw mode, cursor visibility, alternate screen, mouse reporting, or bracketed paste goes through `TerminalController` so `Restore()` always leaves the terminal clean (including on `SIGINT`, `SIGTERM`, context cancellation, and panics).
- **Testing without a TTY:** test components directly using `ParseInputSequence([]byte(...))`, `comp.HandleInput(ev)`, and `StripANSI(comp.Render())`, and test full frames with `app.RenderFrame()`.
