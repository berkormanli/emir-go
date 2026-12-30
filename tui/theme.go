package tui

import "sync"

// ColorScheme holds the 16-color palette roles for a theme.
type ColorScheme struct {
	Primary       int
	Secondary     int
	Success       int
	Warning       int
	Error         int
	Info          int
	Background    int
	Foreground    int
	Border        int
	Shadow        int
	TextPrimary   int
	TextSecondary int
	TextDisabled  int
	Selection     int
	SelectionText int
	Focus         int
	Hover         int
	Active        int
	Link          int
	Visited       int
	Highlight     int
	Muted         int
}

// BorderType selects a predefined border style.
type BorderType string

const (
	BorderSingle  BorderType = "single"
	BorderDouble  BorderType = "double"
	BorderRounded BorderType = "rounded"
	BorderThick   BorderType = "thick"
	BorderASCII   BorderType = "ascii"
	BorderNone    BorderType = "none"
)

// BorderChars contains the box-drawing glyphs for a border.
type BorderChars struct {
	TopLeft     string
	TopRight    string
	BottomLeft  string
	BottomRight string
	Horizontal  string
	Vertical    string
	Cross       string
	LeftT       string
	RightT      string
	TopT        string
	BottomT     string
}

// BorderStyle configures border rendering for a theme.
type BorderStyle struct {
	Type  BorderType
	Color int
	Chars *BorderChars
}

// Spacing holds theme default padding, margin, and gap values.
type Spacing struct {
	Padding Insets
	Margin  Insets
	Gap     int
}

// Typography holds text style flags for a theme role.
type Typography struct {
	Bold          bool
	Italic        bool
	Underline     bool
	Strikethrough bool
	Dim           bool
}

// TypographySet defines typography roles in a theme.
type TypographySet struct {
	Default Typography
	Heading Typography
	Label   Typography
	Button  Typography
	Input   Typography
	Error   Typography
}

// Theme bundles colors, borders, spacing, and typography.
type Theme struct {
	Name        string
	Description string
	Colors      ColorScheme
	Borders     BorderStyle
	Spacing     Spacing
	Typography  TypographySet
	Shadows     bool
	Animations  bool
}

// BorderCharsMap maps border types to their Unicode/ASCII glyphs.
var BorderCharsMap = map[BorderType]BorderChars{
	BorderSingle: {
		TopLeft: "┌", TopRight: "┐", BottomLeft: "└", BottomRight: "┘",
		Horizontal: "─", Vertical: "│", Cross: "┼",
		LeftT: "├", RightT: "┤", TopT: "┬", BottomT: "┴",
	},
	BorderDouble: {
		TopLeft: "╔", TopRight: "╗", BottomLeft: "╚", BottomRight: "╝",
		Horizontal: "═", Vertical: "║", Cross: "╬",
		LeftT: "╠", RightT: "╣", TopT: "╦", BottomT: "╩",
	},
	BorderRounded: {
		TopLeft: "╭", TopRight: "╮", BottomLeft: "╰", BottomRight: "╯",
		Horizontal: "─", Vertical: "│", Cross: "┼",
		LeftT: "├", RightT: "┤", TopT: "┬", BottomT: "┴",
	},
	BorderThick: {
		TopLeft: "┏", TopRight: "┓", BottomLeft: "┗", BottomRight: "┛",
		Horizontal: "━", Vertical: "┃", Cross: "╋",
		LeftT: "┣", RightT: "┫", TopT: "┳", BottomT: "┻",
	},
	BorderASCII: {
		TopLeft: "+", TopRight: "+", BottomLeft: "+", BottomRight: "+",
		Horizontal: "-", Vertical: "|", Cross: "+",
		LeftT: "+", RightT: "+", TopT: "+", BottomT: "+",
	},
	BorderNone: {},
}

// Built-in themes matching emir.
var (
	LightTheme = Theme{
		Name:        "Light",
		Description: "Default light theme with bright colors",
		Colors: ColorScheme{
			Primary: 4, Secondary: 5, Success: 2, Warning: 3, Error: 1, Info: 6,
			Background: 15, Foreground: 0, Border: 8, Shadow: 8,
			TextPrimary: 0, TextSecondary: 8, TextDisabled: 7,
			Selection: 4, SelectionText: 15, Focus: 4, Hover: 12, Active: 4,
			Link: 4, Visited: 5, Highlight: 11, Muted: 8,
		},
		Borders: BorderStyle{Type: BorderSingle, Color: 8},
		Spacing: Spacing{Padding: Insets{Top: 1, Right: 2, Bottom: 1, Left: 2}, Gap: 1},
		Typography: TypographySet{
			Heading: Typography{Bold: true},
			Button:  Typography{Bold: true},
			Error:   Typography{Bold: true},
		},
		Animations: true,
	}

	DarkTheme = Theme{
		Name:        "Dark",
		Description: "Default dark theme with muted colors",
		Colors: ColorScheme{
			Primary: 12, Secondary: 13, Success: 10, Warning: 11, Error: 9, Info: 14,
			Background: 0, Foreground: 15, Border: 8, Shadow: 0,
			TextPrimary: 15, TextSecondary: 7, TextDisabled: 8,
			Selection: 4, SelectionText: 15, Focus: 12, Hover: 4, Active: 12,
			Link: 14, Visited: 13, Highlight: 11, Muted: 8,
		},
		Borders: BorderStyle{Type: BorderSingle, Color: 8},
		Spacing: Spacing{Padding: Insets{Top: 1, Right: 2, Bottom: 1, Left: 2}, Gap: 1},
		Typography: TypographySet{
			Heading: Typography{Bold: true},
			Label:   Typography{Dim: true},
			Button:  Typography{Bold: true},
			Error:   Typography{Bold: true},
		},
		Shadows:    true,
		Animations: true,
	}

	HighContrastTheme = Theme{
		Name:        "High Contrast",
		Description: "High contrast theme for better visibility",
		Colors: ColorScheme{
			Primary: 15, Secondary: 11, Success: 10, Warning: 11, Error: 9, Info: 14,
			Background: 0, Foreground: 15, Border: 15, Shadow: 8,
			TextPrimary: 15, TextSecondary: 11, TextDisabled: 8,
			Selection: 11, SelectionText: 0, Focus: 15, Hover: 11, Active: 15,
			Link: 14, Visited: 13, Highlight: 11, Muted: 8,
		},
		Borders: BorderStyle{Type: BorderDouble, Color: 15},
		Spacing: Spacing{Padding: Insets{Top: 1, Right: 3, Bottom: 1, Left: 3}, Margin: InsetsAll(1), Gap: 2},
		Typography: TypographySet{
			Default: Typography{Bold: true},
			Heading: Typography{Bold: true, Underline: true},
			Label:   Typography{Bold: true},
			Button:  Typography{Bold: true, Underline: true},
			Input:   Typography{Bold: true},
			Error:   Typography{Bold: true, Underline: true},
		},
	}

	MinimalTheme = Theme{
		Name:        "Minimal",
		Description: "Minimal theme with no borders",
		Colors: ColorScheme{
			Primary: 7, Secondary: 8, Success: 2, Warning: 3, Error: 1, Info: 6,
			Background: 0, Foreground: 7, Border: 0, Shadow: 0,
			TextPrimary: 7, TextSecondary: 8, TextDisabled: 8,
			Selection: 7, SelectionText: 0, Focus: 7, Hover: 8, Active: 7,
			Link: 6, Visited: 5, Highlight: 3, Muted: 8,
		},
		Borders: BorderStyle{Type: BorderNone},
		Spacing: Spacing{Padding: InsetsVH(0, 1)},
	}
)

// ThemeManager manages the active theme and detected terminal capabilities.
type ThemeManager struct {
	mu      sync.RWMutex
	current Theme
	colors  int
	unicode bool
}

var (
	defaultThemeManagerOnce sync.Once
	defaultThemeManager     *ThemeManager
)

// DefaultThemeManager returns the shared process-wide ThemeManager.
func DefaultThemeManager() *ThemeManager {
	defaultThemeManagerOnce.Do(func() {
		defaultThemeManager = NewThemeManager()
	})
	return defaultThemeManager
}

// NewThemeManager creates a ThemeManager initialized to DarkTheme with 16 colors
// and Unicode enabled.
func NewThemeManager() *ThemeManager {
	return &ThemeManager{
		current: DarkTheme,
		colors:  16,
		unicode: true,
	}
}

// SetTheme sets the active theme.
func (tm *ThemeManager) SetTheme(theme Theme) {
	tm.mu.Lock()
	tm.current = theme
	tm.mu.Unlock()
}

// SetThemeByName activates a built-in theme ("light", "dark", "high-contrast",
// "minimal"). Returns false if the name is unknown.
func (tm *ThemeManager) SetThemeByName(name string) bool {
	switch name {
	case "light", "Light":
		tm.SetTheme(LightTheme)
	case "dark", "Dark":
		tm.SetTheme(DarkTheme)
	case "high-contrast", "High Contrast", "highContrast":
		tm.SetTheme(HighContrastTheme)
	case "minimal", "Minimal":
		tm.SetTheme(MinimalTheme)
	default:
		return false
	}
	return true
}

// CurrentTheme returns a copy of the active theme.
func (tm *ThemeManager) CurrentTheme() Theme {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.current
}

// ColorCapabilities returns the configured color count.
func (tm *ThemeManager) ColorCapabilities() int {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.colors
}

// SetColorCapabilities sets the detected color count.
func (tm *ThemeManager) SetColorCapabilities(colors int) {
	tm.mu.Lock()
	tm.colors = colors
	tm.mu.Unlock()
}

// UnicodeEnabled reports whether Unicode box-drawing glyphs may be used.
func (tm *ThemeManager) UnicodeEnabled() bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.unicode
}

// SetUnicodeEnabled enables or disables Unicode box-drawing glyphs.
func (tm *ThemeManager) SetUnicodeEnabled(enabled bool) {
	tm.mu.Lock()
	tm.unicode = enabled
	tm.mu.Unlock()
}

// EffectiveBorderChars returns the glyphs for the given border type, falling
// back to ASCII borders when Unicode is disabled.
func (tm *ThemeManager) EffectiveBorderChars(bt BorderType) BorderChars {
	if bt == BorderNone {
		return BorderCharsMap[BorderNone]
	}
	if !tm.UnicodeEnabled() {
		return BorderCharsMap[BorderASCII]
	}
	if chars, ok := BorderCharsMap[bt]; ok {
		return chars
	}
	return BorderCharsMap[BorderSingle]
}
