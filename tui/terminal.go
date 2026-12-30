package tui

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/term"
)

// TerminalController manages low-level terminal state (raw mode, alternate
// screen, cursor visibility, mouse reporting, bracketed paste) and capability
// detection. All mode changes are tracked so Restore cleanly reverts them.
type TerminalController struct {
	mu           sync.Mutex
	in           *os.File
	out          *os.File
	rawState     *term.State
	state        TerminalState
	Capabilities TerminalCapabilities
}

// NewTerminalController creates a controller bound to os.Stdin and os.Stdout.
func NewTerminalController() *TerminalController {
	return NewTerminalControllerWithIO(os.Stdin, os.Stdout)
}

// NewTerminalControllerWithIO creates a controller bound to custom files (useful
// for testing).
func NewTerminalControllerWithIO(in, out *os.File) *TerminalController {
	tc := &TerminalController{
		in:  in,
		out: out,
		state: TerminalState{
			CursorVisible: true,
		},
	}
	tc.Capabilities = tc.DetectCapabilities()
	return tc
}

// Write writes raw bytes directly to the output file.
func (tc *TerminalController) Write(data string) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.out == nil {
		return nil
	}
	_, err := tc.out.WriteString(data)
	return err
}

// EnableRawMode switches stdin into raw mode when connected to a TTY.
func (tc *TerminalController) EnableRawMode() error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.state.RawMode || tc.in == nil {
		return nil
	}
	fd := int(tc.in.Fd())
	if !term.IsTerminal(fd) {
		return nil
	}
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	tc.rawState = oldState
	tc.state.RawMode = true
	return nil
}

// DisableRawMode restores the saved terminal line discipline.
func (tc *TerminalController) DisableRawMode() error {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return tc.disableRawModeLocked()
}

func (tc *TerminalController) disableRawModeLocked() error {
	if !tc.state.RawMode || tc.rawState == nil || tc.in == nil {
		tc.state.RawMode = false
		tc.rawState = nil
		return nil
	}
	err := term.Restore(int(tc.in.Fd()), tc.rawState)
	tc.state.RawMode = false
	tc.rawState = nil
	return err
}

// ClearScreen clears the terminal and moves the cursor to (1, 1).
func (tc *TerminalController) ClearScreen() {
	_ = tc.Write(ClearScreen() + MoveCursor(1, 1))
}

// MoveCursor moves the cursor to a 1-based terminal coordinate.
func (tc *TerminalController) MoveCursor(x, y int) {
	_ = tc.Write(MoveCursor(x, y))
}

// HideCursor hides the terminal cursor.
func (tc *TerminalController) HideCursor() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.state.CursorVisible && tc.out != nil {
		_, _ = tc.out.WriteString(HideCursor())
		tc.state.CursorVisible = false
	}
}

// ShowCursor restores cursor visibility.
func (tc *TerminalController) ShowCursor() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.showCursorLocked()
}

func (tc *TerminalController) showCursorLocked() {
	if !tc.state.CursorVisible && tc.out != nil {
		_, _ = tc.out.WriteString(ShowCursor())
		tc.state.CursorVisible = true
	}
}

// EnterAlternateScreen switches to the alternate screen buffer.
func (tc *TerminalController) EnterAlternateScreen() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if !tc.state.AlternateScreen && tc.out != nil {
		_, _ = tc.out.WriteString(EnterAlternateScreen())
		tc.state.AlternateScreen = true
	}
}

// ExitAlternateScreen leaves the alternate screen buffer.
func (tc *TerminalController) ExitAlternateScreen() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.exitAlternateScreenLocked()
}

func (tc *TerminalController) exitAlternateScreenLocked() {
	if tc.state.AlternateScreen && tc.out != nil {
		_, _ = tc.out.WriteString(ExitAlternateScreen())
		tc.state.AlternateScreen = false
	}
}

// EnableMouse enables SGR mouse reporting when supported by the terminal.
func (tc *TerminalController) EnableMouse(trackMotion bool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if !tc.state.MouseEnabled && tc.Capabilities.Mouse && tc.out != nil {
		_, _ = tc.out.WriteString(EnableMouse(trackMotion))
		tc.state.MouseEnabled = true
	}
}

// DisableMouse disables mouse reporting.
func (tc *TerminalController) DisableMouse() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.disableMouseLocked()
}

func (tc *TerminalController) disableMouseLocked() {
	if tc.state.MouseEnabled && tc.out != nil {
		_, _ = tc.out.WriteString(DisableMouse())
		tc.state.MouseEnabled = false
	}
}

// EnableBracketedPaste enables bracketed paste mode.
func (tc *TerminalController) EnableBracketedPaste() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if !tc.state.BracketedPaste && tc.out != nil {
		_, _ = tc.out.WriteString(EnableBracketedPaste())
		tc.state.BracketedPaste = true
	}
}

// DisableBracketedPaste disables bracketed paste mode.
func (tc *TerminalController) DisableBracketedPaste() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.disableBracketedPasteLocked()
}

func (tc *TerminalController) disableBracketedPasteLocked() {
	if tc.state.BracketedPaste && tc.out != nil {
		_, _ = tc.out.WriteString(DisableBracketedPaste())
		tc.state.BracketedPaste = false
	}
}

// Restore idempotently reverts all terminal modes modified by this controller.
func (tc *TerminalController) Restore() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.disableMouseLocked()
	tc.disableBracketedPasteLocked()
	tc.showCursorLocked()
	tc.exitAlternateScreenLocked()
	_ = tc.disableRawModeLocked()
}

// State returns a snapshot of the tracked terminal state.
func (tc *TerminalController) State() TerminalState {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return tc.state
}

// TerminalSize returns the current terminal dimensions, defaulting to 80x24
// when stdout is not a TTY or size cannot be queried.
func (tc *TerminalController) TerminalSize() Size {
	tc.mu.Lock()
	out := tc.out
	tc.mu.Unlock()
	if out != nil && term.IsTerminal(int(out.Fd())) {
		if w, h, err := term.GetSize(int(out.Fd())); err == nil && w > 0 && h > 0 {
			return Size{Width: w, Height: h}
		}
	}
	return Size{Width: 80, Height: 24}
}

// IsTTY reports whether both stdin and stdout are attached to a terminal.
func (tc *TerminalController) IsTTY() bool {
	if tc.in == nil || tc.out == nil {
		return false
	}
	return term.IsTerminal(int(tc.in.Fd())) && term.IsTerminal(int(tc.out.Fd()))
}

// DetectCapabilities inspects environment variables to determine color depth,
// Unicode support, mouse support, and alternate screen availability.
func (tc *TerminalController) DetectCapabilities() TerminalCapabilities {
	termEnv := strings.ToLower(os.Getenv("TERM"))
	colorTerm := strings.ToLower(os.Getenv("COLORTERM"))
	noColor := os.Getenv("NO_COLOR") != ""
	forceColor := os.Getenv("FORCE_COLOR")

	colors := 16
	switch {
	case noColor && forceColor == "":
		colors = 0
	case forceColor == "0":
		colors = 0
	case forceColor == "1":
		colors = 16
	case forceColor == "2":
		colors = 256
	case forceColor == "3":
		colors = 16777216
	case termEnv == "dumb" || termEnv == "unknown" || termEnv == "":
		if os.Getenv("WT_SESSION") == "" && colorTerm == "" {
			colors = 0
		}
	case strings.Contains(colorTerm, "truecolor") || strings.Contains(colorTerm, "24bit"):
		colors = 16777216
	case strings.Contains(termEnv, "256color"):
		colors = 256
	}

	locale := strings.ToUpper(os.Getenv("LC_ALL") + os.Getenv("LC_CTYPE") + os.Getenv("LANG"))
	unicode := strings.Contains(locale, "UTF-8") || strings.Contains(locale, "UTF8") || os.Getenv("WT_SESSION") != ""

	kind := detectTerminalKind()
	interactive := kind != TerminalDumb && termEnv != "unknown"
	caps := TerminalCapabilities{
		Colors:          colors,
		Unicode:         unicode,
		Mouse:           interactive && kind != TerminalLinuxConsole,
		AlternateScreen: interactive && kind != TerminalLinuxConsole,
	}

	tc.mu.Lock()
	tc.Capabilities = caps
	tc.mu.Unlock()
	return caps
}

// DetectPlatform returns OS and terminal environment metadata.
func (tc *TerminalController) DetectPlatform() PlatformInfo {
	ci := os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" || os.Getenv("GITLAB_CI") != ""
	return PlatformInfo{
		Platform:  runtime.GOOS,
		IsWindows: runtime.GOOS == "windows",
		Terminal:  detectTerminalKind(),
		IsCI:      ci,
		IsTTY:     tc.IsTTY(),
	}
}

// IsTUISupported reports whether full-screen interactive mode is supported.
func (tc *TerminalController) IsTUISupported() bool {
	return tc.UnsupportedReason() == ""
}

// UnsupportedReason returns a human-readable explanation if TUI mode is
// unavailable, or an empty string if supported.
func (tc *TerminalController) UnsupportedReason() string {
	if !tc.IsTTY() {
		return "stdin or stdout is not a TTY"
	}
	termEnv := strings.ToLower(os.Getenv("TERM"))
	if termEnv == "dumb" || termEnv == "unknown" {
		return fmt.Sprintf("TERM=%s does not support interactive mode", termEnv)
	}
	return ""
}

// SupportLevel classifies the terminal's level of TUI support.
func (tc *TerminalController) SupportLevel() SupportLevel {
	if !tc.IsTUISupported() {
		return SupportNone
	}
	caps := tc.DetectCapabilities()
	if caps.Unicode && caps.Colors >= 16 && caps.AlternateScreen {
		return SupportFull
	}
	return SupportBasic
}

func detectTerminalKind() TerminalKind {
	termEnv := strings.ToLower(os.Getenv("TERM"))
	termProg := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	switch {
	case os.Getenv("WT_SESSION") != "":
		return TerminalWindowsTerminal
	case os.Getenv("ConEmuPID") != "":
		return TerminalConEmu
	case termProg == "vscode":
		return TerminalVSCode
	case termProg == "iterm.app":
		return TerminalITerm
	case termProg == "apple_terminal":
		return TerminalAppleTerminal
	case os.Getenv("TMUX") != "":
		return TerminalTmux
	case strings.HasPrefix(termEnv, "screen"):
		return TerminalScreen
	case strings.Contains(termEnv, "xterm"):
		return TerminalXterm
	case termEnv == "linux":
		return TerminalLinuxConsole
	case termEnv == "dumb":
		return TerminalDumb
	case strings.Contains(strings.ToLower(os.Getenv("MSYSTEM")), "mingw"):
		return TerminalMinTTY
	case runtime.GOOS == "windows":
		return TerminalConHost
	default:
		return TerminalUnknown
	}
}
