// Package tui provides a terminal UI runtime, ANSI/grapheme utilities,
// differential ScreenBuffer rendering, escape-sequence input parsing, focus
// routing, theming, layout containers, and primitive components.
package tui

// Position represents a 0-based coordinate in terminal cells.
type Position struct {
	X int
	Y int
}

// Size represents dimensions in terminal cells.
type Size struct {
	Width  int
	Height int
}

// Rect represents a rectangle in terminal cell coordinates.
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// TerminalState tracks which terminal modes have been changed so Restore can
// reset them cleanly.
type TerminalState struct {
	RawMode         bool
	CursorVisible   bool
	AlternateScreen bool
	MouseEnabled    bool
	BracketedPaste  bool
}

// TerminalCapabilities describes features supported by the current terminal.
type TerminalCapabilities struct {
	// Colors is the supported color count: 0, 16, 256, or 16777216 (24-bit).
	Colors          int
	Unicode         bool
	Mouse           bool
	AlternateScreen bool
}

// TerminalKind identifies a terminal emulator or console host.
type TerminalKind string

const (
	TerminalWindowsTerminal TerminalKind = "windows-terminal"
	TerminalConEmu          TerminalKind = "conemu"
	TerminalVSCode          TerminalKind = "vscode"
	TerminalConHost         TerminalKind = "conhost"
	TerminalMinTTY          TerminalKind = "mintty"
	TerminalITerm           TerminalKind = "iterm"
	TerminalAppleTerminal   TerminalKind = "apple-terminal"
	TerminalTmux            TerminalKind = "tmux"
	TerminalScreen          TerminalKind = "screen"
	TerminalXterm           TerminalKind = "xterm"
	TerminalLinuxConsole    TerminalKind = "linux-console"
	TerminalDumb            TerminalKind = "dumb"
	TerminalUnknown         TerminalKind = "unknown"
)

// PlatformInfo describes the host OS and terminal environment.
type PlatformInfo struct {
	Platform  string
	IsWindows bool
	Terminal  TerminalKind
	IsCI      bool
	IsTTY     bool
}

// SupportLevel classifies how much of the TUI feature set is supported.
type SupportLevel string

const (
	SupportFull  SupportLevel = "full"
	SupportBasic SupportLevel = "basic"
	SupportNone  SupportLevel = "none"
)

// ValidationState stores validation results for a component or field.
type ValidationState struct {
	Valid    bool
	Errors   []string
	Warnings []string
}

// MouseButton identifies the button involved in a mouse event.
type MouseButton string

const (
	MouseNone      MouseButton = "none"
	MouseLeft      MouseButton = "left"
	MouseMiddle    MouseButton = "middle"
	MouseRight     MouseButton = "right"
	MouseWheelUp   MouseButton = "wheel-up"
	MouseWheelDown MouseButton = "wheel-down"
)

// MouseAction identifies the kind of mouse action.
type MouseAction string

const (
	MousePress   MouseAction = "press"
	MouseRelease MouseAction = "release"
	MouseMove    MouseAction = "move"
	MouseDrag    MouseAction = "drag"
	MouseScroll  MouseAction = "scroll"
)

// MouseEvent is a normalized mouse event in 0-based terminal cell coordinates.
type MouseEvent struct {
	X      int
	Y      int
	Button MouseButton
	Action MouseAction
	Ctrl   bool
	Alt    bool
	Shift  bool
}

// InputEventType identifies the kind of terminal input event.
type InputEventType string

const (
	EventKey   InputEventType = "key"
	EventMouse InputEventType = "mouse"
	EventPaste InputEventType = "paste"
)

// InputEvent represents a keyboard, mouse, or bracketed paste event.
type InputEvent struct {
	Type  InputEventType
	Key   string
	Text  string
	Ctrl  bool
	Alt   bool
	Shift bool
	Mouse *MouseEvent
}

// Component is the core contract implemented by every TUI component.
// Render must return exactly Size().Height lines, each exactly Size().Width
// terminal cells wide (ANSI sequences allowed).
type Component interface {
	ID() string
	Position() Position
	SetPosition(Position)
	Size() Size
	SetSize(Size)
	Visible() bool
	SetVisible(bool)
	Focusable() bool
	Focused() bool
	Focus()
	Blur()
	IsDirty() bool
	MarkDirty()
	MarkClean()
	Render() string
	HandleInput(InputEvent) bool
	Destroy()
}

// Container is implemented by layout components that host child components.
type Container interface {
	Component
	Children() []Component
}

// MarginProvider reports the offset from a container's origin to its framed
// content (used by FocusManager for accurate mouse hit-testing).
type MarginProvider interface {
	MarginOffset() Position
}

// RenderOriginProvider allows overlaid components to render at a screen origin
// distinct from Position().
type RenderOriginProvider interface {
	RenderOrigin() Position
}

// ScreenSizeAware is implemented by components that center or size themselves
// relative to the full terminal dimensions.
type ScreenSizeAware interface {
	UpdateScreenSize(Size)
}

// BaseComponent provides default state and lifecycle methods for components.
// Embed BaseComponent in custom component structs and override Render,
// HandleInput, and any hooks as needed.
type BaseComponent struct {
	id         string
	position   Position
	size       Size
	visible    bool
	focusable  bool
	focused    bool
	dirty      bool
	Data       any
	Validation ValidationState

	// Optional lifecycle callbacks.
	OnFocus   func()
	OnBlur    func()
	OnDestroy func()
	// Internal hook invoked after SetSize changes dimensions (e.g. Box/Flex/Grid).
	onResize func(Size)
}

// NewBaseComponent creates an initialized BaseComponent. Focusable defaults to
// true and Dirty defaults to true.
func NewBaseComponent(id string, pos Position, size Size) BaseComponent {
	if size.Width < 0 {
		size.Width = 0
	}
	if size.Height < 0 {
		size.Height = 0
	}
	return BaseComponent{
		id:        id,
		position:  pos,
		size:      size,
		visible:   true,
		focusable: true,
		dirty:     true,
		Validation: ValidationState{
			Valid: true,
		},
	}
}

func (b *BaseComponent) ID() string          { return b.id }
func (b *BaseComponent) Position() Position  { return b.position }
func (b *BaseComponent) SetPosition(p Position) {
	if b.position != p {
		b.position = p
		b.dirty = true
	}
}
func (b *BaseComponent) Size() Size { return b.size }
func (b *BaseComponent) SetSize(s Size) {
	if s.Width < 0 {
		s.Width = 0
	}
	if s.Height < 0 {
		s.Height = 0
	}
	changed := b.size != s
	b.size = s
	if b.onResize != nil {
		b.onResize(s)
	}
	if changed {
		b.dirty = true
	}
}
func (b *BaseComponent) Visible() bool { return b.visible }
func (b *BaseComponent) SetVisible(v bool) {
	if b.visible != v {
		b.visible = v
		b.dirty = true
	}
}
func (b *BaseComponent) Focusable() bool      { return b.focusable }
func (b *BaseComponent) SetFocusable(v bool)  { b.focusable = v }
func (b *BaseComponent) Focused() bool        { return b.focused }
func (b *BaseComponent) Focus() {
	if !b.focused {
		b.focused = true
		b.dirty = true
		if b.OnFocus != nil {
			b.OnFocus()
		}
	}
}
func (b *BaseComponent) Blur() {
	if b.focused {
		b.focused = false
		b.dirty = true
		if b.OnBlur != nil {
			b.OnBlur()
		}
	}
}
func (b *BaseComponent) IsDirty() bool { return b.dirty }
func (b *BaseComponent) MarkDirty()    { b.dirty = true }
func (b *BaseComponent) MarkClean()    { b.dirty = false }
func (b *BaseComponent) HandleInput(InputEvent) bool { return false }
func (b *BaseComponent) Destroy() {
	b.Blur()
	if b.OnDestroy != nil {
		b.OnDestroy()
	}
}
