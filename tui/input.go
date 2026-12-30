package tui

import (
	"bytes"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// InputListener handles an input event and returns true if consumed.
type InputListener func(InputEvent) bool

// ParseResult holds events decoded from a chunk plus any trailing bytes that
// may be the prefix of an incomplete escape sequence or bracketed paste.
type ParseResult struct {
	Events []InputEvent
	Rest   []byte
}

var keySequences = map[string]string{
	"\r":       "enter",
	"\n":       "enter",
	"\t":       "tab",
	"\x7f":     "backspace",
	"\x08":     "backspace",
	"\x1b":     "escape",
	" ":        "space",
	"\x1b[A":   "up",
	"\x1b[B":   "down",
	"\x1b[C":   "right",
	"\x1b[D":   "left",
	"\x1bOA":   "up",
	"\x1bOB":   "down",
	"\x1bOC":   "right",
	"\x1bOD":   "left",
	"\x1bOP":   "f1",
	"\x1bOQ":   "f2",
	"\x1bOR":   "f3",
	"\x1bOS":   "f4",
	"\x1b[11~": "f1",
	"\x1b[12~": "f2",
	"\x1b[13~": "f3",
	"\x1b[14~": "f4",
	"\x1b[15~": "f5",
	"\x1b[17~": "f6",
	"\x1b[18~": "f7",
	"\x1b[19~": "f8",
	"\x1b[20~": "f9",
	"\x1b[21~": "f10",
	"\x1b[23~": "f11",
	"\x1b[24~": "f12",
	"\x1b[H":   "home",
	"\x1b[F":   "end",
	"\x1b[1~":  "home",
	"\x1b[4~":  "end",
	"\x1b[7~":  "home",
	"\x1b[8~":  "end",
	"\x1bOH":   "home",
	"\x1bOF":   "end",
	"\x1b[5~":  "pageup",
	"\x1b[6~":  "pagedown",
	"\x1b[2~":  "insert",
	"\x1b[3~":  "delete",
}

var csiLetterKeys = map[byte]string{
	'A': "up", 'B': "down", 'C': "right", 'D': "left",
	'H': "home", 'F': "end",
	'P': "f1", 'Q': "f2", 'R': "f3", 'S': "f4",
}

var csiTildeKeys = map[string]string{
	"1": "home", "2": "insert", "3": "delete", "4": "end",
	"5": "pageup", "6": "pagedown", "7": "home", "8": "end",
	"11": "f1", "12": "f2", "13": "f3", "14": "f4",
	"15": "f5", "17": "f6", "18": "f7", "19": "f8",
	"20": "f9", "21": "f10", "23": "f11", "24": "f12",
}

var ctrlKeyMap = map[byte]string{
	0x01: "a", 0x02: "b", 0x03: "c", 0x04: "d", 0x05: "e",
	0x06: "f", 0x07: "g", 0x08: "h", 0x09: "i", 0x0a: "j",
	0x0b: "k", 0x0c: "l", 0x0d: "m", 0x0e: "n", 0x0f: "o",
	0x10: "p", 0x11: "q", 0x12: "r", 0x13: "s", 0x14: "t",
	0x15: "u", 0x16: "v", 0x17: "w", 0x18: "x", 0x19: "y",
	0x1a: "z", 0x1c: "\\", 0x1d: "]", 0x1e: "^", 0x1f: "_",
}

const (
	maxPendingLen     = 32
	maxPasteBufferLen = 1024 * 1024
)

var (
	pasteStart = []byte("\x1b[200~")
	pasteEnd   = []byte("\x1b[201~")
)

func keyEvent(key string, ctrl, alt, shift bool) InputEvent {
	return InputEvent{
		Type:  EventKey,
		Key:   key,
		Ctrl:  ctrl,
		Alt:   alt,
		Shift: shift,
	}
}

func decodeModifier(param int) (shift, alt, ctrl bool) {
	mask := param - 1
	if mask < 0 {
		mask = 0
	}
	return (mask & 1) != 0, (mask&2) != 0 || (mask&8) != 0, (mask & 4) != 0
}

func decodeMouse(code, x, y int, released bool) *MouseEvent {
	shift := (code & 4) != 0
	alt := (code & 8) != 0
	ctrl := (code & 16) != 0
	motion := (code & 32) != 0
	wheel := (code & 64) != 0
	low := code & 3

	var button MouseButton
	var action MouseAction
	if wheel {
		if low == 0 {
			button = MouseWheelUp
		} else {
			button = MouseWheelDown
		}
		action = MouseScroll
	} else {
		switch low {
		case 0:
			button = MouseLeft
		case 1:
			button = MouseMiddle
		case 2:
			button = MouseRight
		default:
			button = MouseNone
		}
		if motion {
			if button == MouseNone {
				action = MouseMove
			} else {
				action = MouseDrag
			}
		} else if released || low == 3 {
			action = MouseRelease
		} else {
			action = MousePress
		}
	}

	return &MouseEvent{
		X:      x,
		Y:      y,
		Button: button,
		Action: action,
		Ctrl:   ctrl,
		Alt:    alt,
		Shift:  shift,
	}
}

// ParseInputSequence splits raw terminal bytes into InputEvents. Incomplete
// trailing escape sequences, UTF-8 runes, or bracketed pastes are returned in
// Rest so callers can prepend them to the next chunk.
func ParseInputSequence(input []byte) ParseResult {
	var events []InputEvent
	i := 0

	for i < len(input) {
		ch := input[i]

		if ch == 0x1b {
			rem := input[i:]
			if len(rem) == 1 {
				events = append(events, keyEvent("escape", false, false, false))
				i++
				continue
			}

			next := rem[1]

			// CSI sequences: ESC [
			if next == '[' {
				// X10 mouse: ESC [ M <b> <x> <y>
				if len(rem) >= 3 && rem[2] == 'M' {
					if len(rem) < 6 {
						return ParseResult{Events: events, Rest: bytes.Clone(rem)}
					}
					code := int(rem[3]) - 32
					x := int(rem[4]) - 33
					y := int(rem[5]) - 33
					events = append(events, InputEvent{
						Type:  EventMouse,
						Mouse: decodeMouse(code, x, y, false),
					})
					i += 6
					continue
				}

				// Generic CSI: params (0x30-0x3f), intermediates (0x20-0x2f), final (0x40-0x7e)
				j := 2
				for j < len(rem) && rem[j] >= 0x30 && rem[j] <= 0x3f {
					j++
				}
				for j < len(rem) && rem[j] >= 0x20 && rem[j] <= 0x2f {
					j++
				}
				if j >= len(rem) {
					return ParseResult{Events: events, Rest: bytes.Clone(rem)}
				}

				seq := string(rem[:j+1])
				params := string(rem[2:j])
				final := rem[j]
				i += j + 1

				// SGR mouse: ESC [ < b ; x ; y (M|m)
				if strings.HasPrefix(params, "<") && (final == 'M' || final == 'm') {
					parts := strings.Split(params[1:], ";")
					if len(parts) == 3 {
						code, err1 := strconv.Atoi(parts[0])
						x, err2 := strconv.Atoi(parts[1])
						y, err3 := strconv.Atoi(parts[2])
						if err1 == nil && err2 == nil && err3 == nil {
							events = append(events, InputEvent{
								Type:  EventMouse,
								Mouse: decodeMouse(code, x-1, y-1, final == 'm'),
							})
						}
					}
					continue
				}

				// Exact sequence matches.
				if name, ok := keySequences[seq]; ok {
					events = append(events, keyEvent(name, false, false, false))
					continue
				}

				// Shift+Tab
				if final == 'Z' {
					events = append(events, keyEvent("tab", false, false, true))
					continue
				}

				// Bracketed paste: ESC [ 200 ~ ... ESC [ 201 ~
				if final == '~' && params == "200" {
					endIdx := bytes.Index(input[i:], pasteEnd)
					if endIdx == -1 {
						return ParseResult{Events: events, Rest: bytes.Clone(rem)}
					}
					text := string(input[i : i+endIdx])
					events = append(events, InputEvent{Type: EventPaste, Text: text})
					i += endIdx + len(pasteEnd)
					continue
				}
				if final == '~' && params == "201" {
					continue
				}

				// Modified CSI keys.
				parts := strings.Split(params, ";")
				modParam := 1
				if len(parts) > 1 {
					if v, err := strconv.Atoi(parts[1]); err == nil {
						modParam = v
					}
				}
				shift, alt, ctrl := decodeModifier(modParam)
				if final == '~' {
					if name, ok := csiTildeKeys[parts[0]]; ok {
						events = append(events, keyEvent(name, ctrl, alt, shift))
						continue
					}
				}
				if name, ok := csiLetterKeys[final]; ok {
					events = append(events, keyEvent(name, ctrl, alt, shift))
					continue
				}

				// Focus in/out reports.
				if final == 'I' && params == "" {
					events = append(events, keyEvent("focusin", false, false, false))
					continue
				}
				if final == 'O' && params == "" {
					events = append(events, keyEvent("focusout", false, false, false))
					continue
				}

				// Unknown CSI sequence: ignore.
				continue
			}

			// SS3 sequences: ESC O <char>
			if next == 'O' {
				if len(rem) < 3 {
					return ParseResult{Events: events, Rest: bytes.Clone(rem)}
				}
				seq := string(rem[:3])
				i += 3
				if name, ok := keySequences[seq]; ok {
					events = append(events, keyEvent(name, false, false, false))
				}
				continue
			}

			// Double ESC: emit first as Escape.
			if next == 0x1b {
				events = append(events, keyEvent("escape", false, false, false))
				i++
				continue
			}

			// Alt + key.
			altKey := string(next)
			if name, ok := keySequences[altKey]; ok && next != ' ' {
				events = append(events, keyEvent(name, false, true, false))
				i += 2
				continue
			}
			if name, ok := ctrlKeyMap[next]; ok {
				events = append(events, keyEvent(name, true, true, false))
				i += 2
				continue
			}
			r, size := utf8.DecodeRune(rem[1:])
			if r == utf8.RuneError && size == 1 && !utf8.FullRune(rem[1:]) {
				return ParseResult{Events: events, Rest: bytes.Clone(rem)}
			}
			isUpper := unicode.IsUpper(r)
			events = append(events, keyEvent(strings.ToLower(string(r)), false, true, isUpper))
			i += 1 + size
			continue
		}

		// Special single-byte keys.
		if name, ok := keySequences[string(ch)]; ok {
			events = append(events, keyEvent(name, false, false, false))
			i++
			continue
		}

		// Ctrl+Space
		if ch == 0x00 {
			events = append(events, keyEvent("space", true, false, false))
			i++
			continue
		}

		// Ctrl + letter
		if name, ok := ctrlKeyMap[ch]; ok {
			events = append(events, keyEvent(name, true, false, false))
			i++
			continue
		}

		// Regular printable UTF-8 rune.
		if !utf8.FullRune(input[i:]) {
			return ParseResult{Events: events, Rest: bytes.Clone(input[i:])}
		}
		r, size := utf8.DecodeRune(input[i:])
		events = append(events, keyEvent(string(r), false, false, unicode.IsUpper(r)))
		i += size
	}

	return ParseResult{Events: events}
}

var keyComboAliases = map[string]string{
	"control":    "ctrl",
	"cmd":        "ctrl",
	"meta":       "alt",
	"option":     "alt",
	"opt":        "alt",
	"esc":        "escape",
	"return":     "enter",
	"del":        "delete",
	"ins":        "insert",
	"pgup":       "pageup",
	"pgdn":       "pagedown",
	"page-up":    "pageup",
	"page-down":  "pagedown",
	"arrowup":    "up",
	"arrowdown":  "down",
	"arrowleft":  "left",
	"arrowright": "right",
}

// NormalizeKeyCombo normalizes combinations like "Ctrl+Shift+Up" into
// "ctrl+shift+up" (modifiers ordered ctrl, alt, shift).
func NormalizeKeyCombo(combo string) string {
	lower := strings.ToLower(combo)
	rawParts := strings.Split(lower, "+")
	parts := make([]string, 0, len(rawParts))
	for _, p := range rawParts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	if strings.HasSuffix(combo, "++") || combo == "+" {
		parts = append(parts, "+")
	}

	var hasCtrl, hasAlt, hasShift bool
	key := ""
	for _, raw := range parts {
		part := raw
		if alias, ok := keyComboAliases[raw]; ok {
			part = alias
		}
		switch part {
		case "ctrl":
			hasCtrl = true
		case "alt":
			hasAlt = true
		case "shift":
			hasShift = true
		default:
			key = part
		}
	}

	out := make([]string, 0, 4)
	if hasCtrl {
		out = append(out, "ctrl")
	}
	if hasAlt {
		out = append(out, "alt")
	}
	if hasShift {
		out = append(out, "shift")
	}
	out = append(out, key)
	return strings.Join(out, "+")
}

// EventToKeyCombo converts a key InputEvent to its canonical combo string.
func EventToKeyCombo(ev InputEvent) string {
	if ev.Type != EventKey || ev.Key == "" {
		return ""
	}
	out := make([]string, 0, 4)
	if ev.Ctrl {
		out = append(out, "ctrl")
	}
	if ev.Alt {
		out = append(out, "alt")
	}
	if ev.Shift {
		out = append(out, "shift")
	}
	out = append(out, strings.ToLower(ev.Key))
	return strings.Join(out, "+")
}
