package hybrid

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/berkormanli/emir-go/cli"
	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

// CLIMode controls when HybridCLI runs commands interactively vs as plain CLI.
type CLIMode string

const (
	// ModeCLI runs commands as plain CLI unless `-i` / `--interactive` is passed.
	ModeCLI CLIMode = "cli"
	// ModeTUI runs commands with a TUI handler interactively when on a TTY.
	ModeTUI CLIMode = "tui"
	// ModeAuto runs interactively when both stdin and stdout are TTYs.
	ModeAuto CLIMode = "auto"
)

// Options configures a HybridCLI application.
type Options struct {
	DefaultMode       CLIMode
	TUIEnabled        *bool
	PreserveCLIOutput bool
	Theme             *tui.Theme
	ThemeName         string
	CLIOptions        cli.CLIOptions
}

// Context is passed to every TUICommand.Execute call so commands share state
// and open TUIs configured with the CLI's theme and screen settings.
type Context struct {
	CLI   *HybridCLI
	State *State
	Mode  CLIMode
}

// CreateTUI creates a TUI configured with the parent HybridCLI's theme and
// alternate-screen settings.
func (c *Context) CreateTUI(name string, opts ...tui.Options) *tui.TUI {
	if c != nil && c.CLI != nil {
		return c.CLI.CreateTUI(name, opts...)
	}
	return tui.New(name, "0.1.0", "", opts...)
}

// TUICommand is the interactive counterpart to a cli.Command.
type TUICommand interface {
	Name() string
	Description() string
	Execute(ctx context.Context, args []string, hctx *Context) error
}

// HybridCLI extends cli.CLI with interactive TUI mode (`-i` / `--interactive`),
// shared State, and automatic fallback to plain CLI output without a TTY.
type HybridCLI struct {
	*cli.CLI
	options     Options
	mode        CLIMode
	state       *State
	tuiCommands map[string]TUICommand
	tuiOrder    []string
	ttyCheck    func() bool

	mu          sync.Mutex
	createdTUIs map[*tui.TUI]struct{}
}

// New creates a HybridCLI with the built-in `-i, --interactive` global flag.
func New(name, version, description string, opts ...Options) *HybridCLI {
	var cfg Options
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.DefaultMode == "" {
		cfg.DefaultMode = ModeCLI
	}
	if cfg.TUIEnabled == nil {
		enabled := true
		cfg.TUIEnabled = &enabled
	}
	base := cli.New(name, version, description, cfg.CLIOptions)
	base.AddGlobalOption(cli.Option{
		Short:       "i",
		Long:        "interactive",
		Description: "Launch in interactive TUI mode",
	})
	return &HybridCLI{
		CLI:         base,
		options:     cfg,
		mode:        cfg.DefaultMode,
		state:       NewState(),
		tuiCommands: make(map[string]TUICommand),
		createdTUIs: make(map[*tui.TUI]struct{}),
		ttyCheck: func() bool {
			return tui.NewTerminalController().IsTUISupported()
		},
	}
}

// SetTTYCheck overrides TTY detection (primarily for unit tests).
func (h *HybridCLI) SetTTYCheck(fn func() bool) {
	if fn != nil {
		h.ttyCheck = fn
	}
}

// Mode returns the current operating mode.
func (h *HybridCLI) Mode() CLIMode { return h.mode }

// SetMode changes the operating mode.
func (h *HybridCLI) SetMode(m CLIMode) { h.mode = m }

// State returns the shared State store.
func (h *HybridCLI) State() *State { return h.state }

// SetStateValue stores a value in the shared State store.
func (h *HybridCLI) SetStateValue(key string, value any) { h.state.Set(key, value) }

// GetStateValue reads a value from the shared State store.
func (h *HybridCLI) GetStateValue(key string) (any, bool) { return h.state.Get(key) }

// AddHybridCommand registers a CLI command and its optional interactive counterpart.
func (h *HybridCLI) AddHybridCommand(cmd *cli.Command, tuiCmd TUICommand) *HybridCLI {
	if cmd != nil {
		h.AddCommand(cmd)
	}
	if tuiCmd != nil {
		h.AddTUICommand(tuiCmd)
	}
	return h
}

// AddTUICommand registers a standalone interactive command.
func (h *HybridCLI) AddTUICommand(tuiCmd TUICommand) *HybridCLI {
	if tuiCmd == nil {
		return h
	}
	name := tuiCmd.Name()
	if _, exists := h.tuiCommands[name]; !exists {
		h.tuiOrder = append(h.tuiOrder, name)
	}
	h.tuiCommands[name] = tuiCmd
	return h
}

// GetTUICommand returns the registered TUICommand for name, or nil.
func (h *HybridCLI) GetTUICommand(name string) TUICommand {
	return h.tuiCommands[name]
}

// CreateTUI creates a TUI configured with this HybridCLI's theme and screen settings.
func (h *HybridCLI) CreateTUI(name string, opts ...tui.Options) *tui.TUI {
	var cfg tui.Options
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.AlternateScreen == nil {
		cfg.AlternateScreen = tui.BoolPtr(!h.options.PreserveCLIOutput)
	}
	if cfg.Theme == nil && h.options.Theme != nil {
		cfg.Theme = h.options.Theme
	}
	if cfg.ThemeName == "" && h.options.ThemeName != "" {
		cfg.ThemeName = h.options.ThemeName
	}
	if name == "" {
		name = h.Name
	}
	app := tui.New(name, h.Version, h.Description, cfg)
	h.mu.Lock()
	h.createdTUIs[app] = struct{}{}
	h.mu.Unlock()
	app.OnStop(func() {
		h.mu.Lock()
		delete(h.createdTUIs, app)
		h.mu.Unlock()
	})
	return app
}

// IsTUIRunning reports whether any TUI created by this HybridCLI is currently running.
func (h *HybridCLI) IsTUIRunning() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for app := range h.createdTUIs {
		if app.IsRunning() {
			return true
		}
	}
	return false
}

func (h *HybridCLI) canUseTUI() bool {
	if h.options.TUIEnabled != nil && !*h.options.TUIEnabled {
		return false
	}
	if h.ttyCheck == nil {
		return false
	}
	return h.ttyCheck()
}

func (h *HybridCLI) context(mode CLIMode) *Context {
	return &Context{
		CLI:   h,
		State: h.state,
		Mode:  mode,
	}
}

// stripInteractiveFlag removes `-i` / `--interactive` before `--` and reports
// whether it was present.
func stripInteractiveFlag(args []string) (cleaned []string, found bool) {
	passthroughIdx := slices.Index(args, "--")
	limit := len(args)
	if passthroughIdx != -1 {
		limit = passthroughIdx
	}

	cleaned = make([]string, 0, len(args))
	for i := 0; i < limit; i++ {
		arg := args[i]
		if arg == "-i" || arg == "--interactive" {
			found = true
			continue
		}
		if arg == "--interactive=true" {
			found = true
			continue
		}
		if arg == "--interactive=false" {
			found = false
			continue
		}
		cleaned = append(cleaned, arg)
	}
	if passthroughIdx != -1 {
		cleaned = append(cleaned, args[passthroughIdx:]...)
	}
	return cleaned, found
}

// firstPositional returns the first argument that is not a flag (before `--`).
func firstPositional(args []string) (cmdName string, cmdArgs []string) {
	passthroughIdx := slices.Index(args, "--")
	limit := len(args)
	if passthroughIdx != -1 {
		limit = passthroughIdx
	}
	for i := 0; i < limit; i++ {
		arg := args[i]
		if arg == "" || arg[0] == '-' {
			continue
		}
		cmdArgs = append(cmdArgs, args[i+1:]...)
		return arg, cmdArgs
	}
	return "", nil
}

// Parse runs the command either in interactive TUI mode or as a standard CLI
// command, automatically falling back to CLI execution when no TTY is present.
func (h *HybridCLI) Parse(ctx context.Context, args []string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	cleaned, wantInteractive := stripInteractiveFlag(args)
	if !wantInteractive && (h.mode == ModeTUI || h.mode == ModeAuto) {
		wantInteractive = true
	}

	// Preserve help/version handling regardless of mode.
	passthroughIdx := slices.Index(cleaned, "--")
	checkArgs := cleaned
	if passthroughIdx != -1 {
		checkArgs = cleaned[:passthroughIdx]
	}
	if slices.Contains(checkArgs, "-h") || slices.Contains(checkArgs, "--help") ||
		slices.Contains(checkArgs, "-v") || slices.Contains(checkArgs, "--version") {
		return h.CLI.Parse(ctx, cleaned)
	}

	if wantInteractive && h.canUseTUI() {
		cmdName, cmdArgs := firstPositional(cleaned)
		if cmdName == "" {
			return h.runLauncherMenu(ctx)
		}
		if tuiCmd := h.GetTUICommand(cmdName); tuiCmd != nil {
			return tuiCmd.Execute(ctx, cmdArgs, h.context(ModeTUI))
		}
		// Command has no TUI variant; fall back to CLI handler.
		return h.CLI.Parse(ctx, cleaned)
	}

	// Non-TTY or CLI mode fallback.
	if len(cleaned) == 0 {
		h.ShowHelp()
		return nil
	}
	return h.CLI.Parse(ctx, cleaned)
}

func (h *HybridCLI) runLauncherMenu(ctx context.Context) error {
	if len(h.tuiOrder) == 0 {
		h.ShowHelp()
		return nil
	}

	items := make([]widgets.MenuItem, 0, len(h.tuiOrder))
	for _, name := range h.tuiOrder {
		cmd := h.tuiCommands[name]
		items = append(items, widgets.MenuItem{
			ID:          name,
			Label:       name,
			Description: cmd.Description(),
		})
	}

	app := h.CreateTUI(h.Name)
	var chosen string
	menu := widgets.NewMenu("hybrid-launcher", items, widgets.MenuOptions{
		Title:            h.Name,
		ShowBorder:       tui.BoolPtr(true),
		ShowDescriptions: true,
	})
	menu.SetOnSelect(func(it widgets.MenuItem) {
		chosen = it.ID
		app.Stop()
	})
	menu.SetOnCancel(app.Stop)

	app.SetRootComponent(menu)
	if err := app.Run(ctx); err != nil {
		return err
	}
	if chosen == "" {
		return nil
	}
	cmd := h.tuiCommands[chosen]
	if cmd == nil {
		return fmt.Errorf("Unknown command: %s", chosen)
	}
	return cmd.Execute(ctx, nil, h.context(ModeTUI))
}
