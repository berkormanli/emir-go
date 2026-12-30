package widgets

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// DialogType identifies the kind of dialog.
type DialogType string

const (
	DialogAlert   DialogType = "alert"
	DialogConfirm DialogType = "confirm"
	DialogPrompt  DialogType = "prompt"
	DialogCustom  DialogType = "custom"
)

// DialogButtonsPreset selects a standard set of dialog buttons.
type DialogButtonsPreset string

const (
	ButtonsOK          DialogButtonsPreset = "ok"
	ButtonsOKCancel    DialogButtonsPreset = "ok-cancel"
	ButtonsYesNo       DialogButtonsPreset = "yes-no"
	ButtonsYesNoCancel DialogButtonsPreset = "yes-no-cancel"
	ButtonsRetryCancel DialogButtonsPreset = "retry-cancel"
)

// DialogButton configures one action button in a Dialog.
type DialogButton struct {
	ID        string
	Label     string
	Value     any
	IsDefault bool
	IsCancel  bool
	Style     string // "primary", "secondary", "danger", "success"
	Shortcut  string
	Callback  func()
}

// DialogResult holds the outcome when a Dialog is resolved.
type DialogResult struct {
	ButtonID   string
	Value      any
	InputValue string
	Cancelled  bool
}

// DialogOptions configures a Dialog.
type DialogOptions struct {
	ModalOptions
	Type              DialogType
	Message           string
	ButtonsPreset     DialogButtonsPreset
	Buttons           []DialogButton
	DefaultButton     string
	CancelButton      string
	InputPlaceholder  string
	InputDefaultValue string
	// InputValidation returns an empty string when valid, or an error message.
	InputValidation func(string) string
	Icon            string
	OnResult        func(DialogResult)
}

// Dialog is a Modal with a wrapped message, optional prompt text input, and a
// navigable row of action buttons.
type Dialog struct {
	*Modal
	options        DialogOptions
	buttons        []DialogButton
	selectedButton int
	input          []rune
	cursor         int
	inputError     string
	lastResult     *DialogResult
	onResult       func(DialogResult)
	buttonRow      int
	buttonRanges   [][2]int
}

// NewDialog creates a Dialog sized to fit its message, optional input, and buttons.
func NewDialog(id string, opts DialogOptions) *Dialog {
	if opts.Type == "" {
		opts.Type = DialogAlert
	}
	if opts.ModalOptions.Padding == (tui.Insets{}) {
		opts.ModalOptions.Padding = tui.InsetsVH(1, 2)
	}
	if opts.ModalOptions.CloseOnEscape == nil {
		opts.ModalOptions.CloseOnEscape = tui.BoolPtr(true)
	}
	buttons := resolveDialogButtons(opts)
	selected := 0
	for i, b := range buttons {
		if (opts.DefaultButton != "" && b.ID == opts.DefaultButton) || (opts.DefaultButton == "" && b.IsDefault) {
			selected = i
			break
		}
	}

	input := []rune(opts.InputDefaultValue)
	d := &Dialog{
		Modal:          NewModal(id, opts.ModalOptions),
		options:        opts,
		buttons:        buttons,
		selectedButton: selected,
		input:          input,
		cursor:         len(input),
		onResult:       opts.OnResult,
	}

	w := 48
	msgLines := tui.WrapText(opts.Message, w-6)
	h := len(msgLines) + 5
	if opts.Type == DialogPrompt {
		h += 2
	}
	d.SetSize(tui.Size{Width: w, Height: max(7, h)})
	return d
}

// NewAlertDialog creates a single-OK alert dialog.
func NewAlertDialog(id, title, message string) *Dialog {
	opts := DialogOptions{Type: DialogAlert, Message: message, ButtonsPreset: ButtonsOK}
	opts.Title = title
	return NewDialog(id, opts)
}

// NewConfirmDialog creates a Yes/No confirmation dialog.
func NewConfirmDialog(id, title, message string) *Dialog {
	opts := DialogOptions{Type: DialogConfirm, Message: message, ButtonsPreset: ButtonsYesNo}
	opts.Title = title
	return NewDialog(id, opts)
}

// NewPromptDialog creates a prompt dialog with a single-line text input.
func NewPromptDialog(id, title, message, placeholder string) *Dialog {
	opts := DialogOptions{
		Type:             DialogPrompt,
		Message:          message,
		ButtonsPreset:    ButtonsOKCancel,
		InputPlaceholder: placeholder,
	}
	opts.Title = title
	return NewDialog(id, opts)
}

func resolveDialogButtons(opts DialogOptions) []DialogButton {
	if len(opts.Buttons) > 0 {
		return slices.Clone(opts.Buttons)
	}
	preset := opts.ButtonsPreset
	if preset == "" {
		switch opts.Type {
		case DialogConfirm:
			preset = ButtonsYesNo
		case DialogPrompt:
			preset = ButtonsOKCancel
		default:
			preset = ButtonsOK
		}
	}
	switch preset {
	case ButtonsOKCancel:
		return []DialogButton{
			{ID: "ok", Label: "OK", Value: true, IsDefault: true, Style: "primary"},
			{ID: "cancel", Label: "Cancel", Value: false, IsCancel: true, Style: "secondary"},
		}
	case ButtonsYesNo:
		return []DialogButton{
			{ID: "yes", Label: "Yes", Value: true, IsDefault: true, Style: "primary", Shortcut: "Y"},
			{ID: "no", Label: "No", Value: false, IsCancel: true, Style: "secondary", Shortcut: "N"},
		}
	case ButtonsYesNoCancel:
		return []DialogButton{
			{ID: "yes", Label: "Yes", Value: true, IsDefault: true, Style: "primary", Shortcut: "Y"},
			{ID: "no", Label: "No", Value: false, Style: "secondary", Shortcut: "N"},
			{ID: "cancel", Label: "Cancel", Value: nil, IsCancel: true, Style: "secondary"},
		}
	case ButtonsRetryCancel:
		return []DialogButton{
			{ID: "retry", Label: "Retry", Value: true, IsDefault: true, Style: "primary", Shortcut: "R"},
			{ID: "cancel", Label: "Cancel", Value: false, IsCancel: true, Style: "secondary"},
		}
	default:
		return []DialogButton{
			{ID: "ok", Label: "OK", Value: true, IsDefault: true, Style: "primary"},
		}
	}
}

// SetOnResult registers a callback fired when the dialog resolves.
func (d *Dialog) SetOnResult(fn func(DialogResult)) { d.onResult = fn }

// InputValue returns the current prompt input string.
func (d *Dialog) InputValue() string { return string(d.input) }

// SetInputValue replaces the prompt input string and moves the cursor to the end.
func (d *Dialog) SetInputValue(v string) {
	d.input = []rune(v)
	d.cursor = len(d.input)
	d.inputError = ""
	d.MarkDirty()
}

// SelectedButton returns the currently selected button index.
func (d *Dialog) SelectedButton() int { return d.selectedButton }

// LastResult returns the most recent DialogResult, if resolved.
func (d *Dialog) LastResult() *DialogResult { return d.lastResult }

func (d *Dialog) resolveButton(idx int) bool {
	if idx < 0 || idx >= len(d.buttons) {
		return false
	}
	btn := d.buttons[idx]
	if d.options.Type == DialogPrompt && !btn.IsCancel && d.options.InputValidation != nil {
		if msg := d.options.InputValidation(string(d.input)); msg != "" {
			d.inputError = msg
			d.MarkDirty()
			return true
		}
	}
	d.inputError = ""
	res := DialogResult{
		ButtonID:  btn.ID,
		Value:     btn.Value,
		Cancelled: btn.IsCancel,
	}
	if d.options.Type == DialogPrompt {
		res.InputValue = string(d.input)
	}
	d.lastResult = &res
	if btn.Callback != nil {
		btn.Callback()
	}
	d.Hide()
	if d.onResult != nil {
		d.onResult(res)
	}
	return true
}

func (d *Dialog) cancel() bool {
	for i, b := range d.buttons {
		if (d.options.CancelButton != "" && b.ID == d.options.CancelButton) || (d.options.CancelButton == "" && b.IsCancel) {
			return d.resolveButton(i)
		}
	}
	res := DialogResult{ButtonID: "cancel", Cancelled: true}
	if d.options.Type == DialogPrompt {
		res.InputValue = string(d.input)
	}
	d.lastResult = &res
	d.Hide()
	if d.onResult != nil {
		d.onResult(res)
	}
	return true
}

// HandleInput handles button navigation, prompt text editing, Escape cancel,
// shortcuts, and mouse clicks.
func (d *Dialog) HandleInput(ev tui.InputEvent) bool {
	if !d.IsOpen() {
		return false
	}

	if ev.Type == tui.EventMouse && ev.Mouse != nil && ev.Mouse.Action == tui.MousePress && ev.Mouse.Button == tui.MouseLeft {
		pos := d.Position()
		p := d.Modal.options.Padding
		bi := 0
		if boolOpt(d.Modal.options.ShowBorder, true) && d.Modal.options.BorderStyle != tui.BorderNone {
			bi = 1
		}
		relX := ev.Mouse.X - pos.X - bi - p.Left
		relY := ev.Mouse.Y - pos.Y - bi - p.Top
		if relY == d.buttonRow {
			for i, rng := range d.buttonRanges {
				if relX >= rng[0] && relX < rng[1] {
					d.selectedButton = i
					return d.resolveButton(i)
				}
			}
		}
		return false
	}

	if ev.Type == tui.EventPaste && d.options.Type == DialogPrompt {
		rs := []rune(ev.Text)
		d.input = slices.Insert(d.input, d.cursor, rs...)
		d.cursor += len(rs)
		d.inputError = ""
		d.MarkDirty()
		return true
	}

	if ev.Type != tui.EventKey {
		return false
	}

	switch ev.Key {
	case "tab":
		if len(d.buttons) > 0 {
			if ev.Shift {
				d.selectedButton = (d.selectedButton - 1 + len(d.buttons)) % len(d.buttons)
			} else {
				d.selectedButton = (d.selectedButton + 1) % len(d.buttons)
			}
			d.MarkDirty()
		}
		return true
	case "enter":
		return d.resolveButton(d.selectedButton)
	case "escape":
		return d.cancel()
	}

	if d.options.Type == DialogPrompt {
		switch ev.Key {
		case "left":
			if d.cursor > 0 {
				d.cursor--
				d.MarkDirty()
			}
			return true
		case "right":
			if d.cursor < len(d.input) {
				d.cursor++
				d.MarkDirty()
			}
			return true
		case "home":
			d.cursor = 0
			d.MarkDirty()
			return true
		case "end":
			d.cursor = len(d.input)
			d.MarkDirty()
			return true
		case "backspace":
			if d.cursor > 0 {
				d.input = slices.Delete(d.input, d.cursor-1, d.cursor)
				d.cursor--
				d.inputError = ""
				d.MarkDirty()
			}
			return true
		case "delete":
			if d.cursor < len(d.input) {
				d.input = slices.Delete(d.input, d.cursor, d.cursor+1)
				d.inputError = ""
				d.MarkDirty()
			}
			return true
		case "space":
			d.input = slices.Insert(d.input, d.cursor, ' ')
			d.cursor++
			d.inputError = ""
			d.MarkDirty()
			return true
		}
		if !ev.Ctrl && !ev.Alt && len([]rune(ev.Key)) == 1 {
			r := []rune(ev.Key)[0]
			d.input = slices.Insert(d.input, d.cursor, r)
			d.cursor++
			d.inputError = ""
			d.MarkDirty()
			return true
		}
		return false
	}

	// Non-prompt navigation and button shortcuts.
	switch ev.Key {
	case "left":
		if len(d.buttons) > 0 {
			d.selectedButton = (d.selectedButton - 1 + len(d.buttons)) % len(d.buttons)
			d.MarkDirty()
		}
		return true
	case "right":
		if len(d.buttons) > 0 {
			d.selectedButton = (d.selectedButton + 1) % len(d.buttons)
			d.MarkDirty()
		}
		return true
	}

	if !ev.Ctrl && !ev.Alt && len(ev.Key) == 1 {
		k := strings.ToLower(ev.Key)
		for i, b := range d.buttons {
			if b.Shortcut != "" && strings.ToLower(b.Shortcut) == k {
				d.selectedButton = i
				return d.resolveButton(i)
			}
		}
	}

	return false
}

// Render draws the dialog message, optional prompt field, validation error,
// and button row inside the modal frame.
func (d *Dialog) Render() string {
	defer d.MarkClean()
	sz := d.Size()
	p := d.Modal.options.Padding
	bi := 0
	if boolOpt(d.Modal.options.ShowBorder, true) && d.Modal.options.BorderStyle != tui.BorderNone {
		bi = 1
	}
	contentW := max(1, sz.Width-bi*2-p.Left-p.Right)
	caps := d.theme.ColorCapabilities()
	colors := d.theme.CurrentTheme().Colors

	msg := d.options.Message
	if d.options.Icon != "" {
		msg = d.options.Icon + " " + msg
	}
	body := tui.WrapText(msg, contentW)

	if d.options.Type == DialogPrompt {
		body = append(body, "")
		val := string(d.input)
		display := val
		style := ""
		if val == "" && d.options.InputPlaceholder != "" {
			display = d.options.InputPlaceholder
			if caps > 0 {
				style = tui.Dim()
			}
		} else {
			display = val + "_"
		}
		field := "[" + tui.Fit(display, max(1, contentW-2)) + "]"
		if style != "" {
			field = "[" + style + tui.Fit(display, max(1, contentW-2)) + tui.Reset() + "]"
		}
		body = append(body, field)
		if d.inputError != "" {
			errLine := tui.Truncate(d.inputError, contentW, "…")
			if caps > 0 {
				errLine = tui.SetForegroundColor(colors.Error) + errLine + tui.Reset()
			}
			body = append(body, errLine)
		}
	}

	body = append(body, "")
	d.buttonRow = len(body)

	// Build centered button bar and record click hit ranges.
	btnTexts := make([]string, len(d.buttons))
	btnWidths := make([]int, len(d.buttons))
	totalBtnW := 0
	for i, b := range d.buttons {
		raw := " " + b.Label + " "
		if i == d.selectedButton {
			raw = "[" + raw + "]"
		} else {
			raw = " " + raw + " "
		}
		bw := tui.VisibleLength(raw)
		btnWidths[i] = bw
		totalBtnW += bw
		if i > 0 {
			totalBtnW += 2
		}
		if i == d.selectedButton {
			if caps > 0 {
				btnTexts[i] = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + raw + tui.Reset()
			} else {
				btnTexts[i] = tui.Reverse() + raw + tui.Reset()
			}
		} else {
			btnTexts[i] = raw
		}
	}

	startX := max(0, (contentW-totalBtnW)/2)
	d.buttonRanges = make([][2]int, len(d.buttons))
	curX := startX
	var bar strings.Builder
	bar.WriteString(strings.Repeat(" ", startX))
	for i, txt := range btnTexts {
		if i > 0 {
			bar.WriteString("  ")
			curX += 2
		}
		d.buttonRanges[i] = [2]int{curX, curX + btnWidths[i]}
		bar.WriteString(txt)
		curX += btnWidths[i]
	}
	body = append(body, bar.String())

	return d.composeOverBackdrop(d.renderPanel(body))
}
