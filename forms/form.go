package forms

import (
	"slices"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// FormData maps field names to submitted values.
type FormData = map[string]any

// FormOptions configures a Form component.
type FormOptions struct {
	Title         string
	ShowBorder    *bool
	ShowLabels    *bool
	LabelPosition string // "left" (default) or "top"
	SubmitText    string
	CancelText    string
	BorderStyle   tui.BorderType
}

// Form hosts a vertical list of Fields plus Submit and Cancel buttons, handling
// focus traversal, dropdown WantsKey capture, inline validation, and submission.
type Form struct {
	tui.BaseComponent
	fields       []Field
	options      FormOptions
	focusedIndex int // 0..len(fields)-1 for fields, len(fields) for Submit, len(fields)+1 for Cancel
	theme        *tui.ThemeManager

	onSubmit func(FormData)
	onCancel func()
	onChange func(FormData)
}

// NewForm creates a Form component sized to accommodate its fields and buttons.
func NewForm(id string, fields []Field, opts ...FormOptions) *Form {
	var cfg FormOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.SubmitText == "" {
		cfg.SubmitText = "Submit"
	}
	if cfg.CancelText == "" {
		cfg.CancelText = "Cancel"
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderSingle
	}
	if cfg.LabelPosition == "" {
		cfg.LabelPosition = "left"
	}
	cloned := slices.Clone(fields)
	h := max(7, len(cloned)*2+4)
	if cfg.LabelPosition == "top" {
		h = max(9, len(cloned)*3+4)
	}
	f := &Form{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 54, Height: h}),
		fields:        cloned,
		options:       cfg,
		theme:         tui.DefaultThemeManager(),
	}
	for _, field := range f.fields {
		if bf, ok := field.(interface{ SetOnChange(func(any)) }); ok {
			bf.SetOnChange(func(any) {
				if f.onChange != nil {
					f.onChange(f.Values())
				}
			})
		}
	}
	f.syncFieldFocus()
	return f
}

func boolDef(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func (f *Form) SetOnSubmit(fn func(FormData)) { f.onSubmit = fn }
func (f *Form) SetOnCancel(fn func())         { f.onCancel = fn }
func (f *Form) SetOnChange(fn func(FormData)) { f.onChange = fn }

// Fields returns a copy of the registered fields.
func (f *Form) Fields() []Field { return slices.Clone(f.fields) }

// Field returns the field matching name, or nil.
func (f *Form) Field(name string) Field {
	for _, fld := range f.fields {
		if fld.Name() == name {
			return fld
		}
	}
	return nil
}

// FocusedIndex returns the currently focused slot index.
func (f *Form) FocusedIndex() int { return f.focusedIndex }

// Values returns a snapshot map of all field values.
func (f *Form) Values() FormData {
	data := make(FormData, len(f.fields))
	for _, fld := range f.fields {
		data[fld.Name()] = fld.Value()
	}
	return data
}

// Validate runs validation across all fields and returns true if all pass.
func (f *Form) Validate() bool {
	valid := true
	for _, fld := range f.fields {
		if !fld.Validate().Valid {
			valid = false
		}
	}
	f.MarkDirty()
	return valid
}

// Submit validates and triggers OnSubmit if valid. Returns true on success.
func (f *Form) Submit() bool {
	if !f.Validate() {
		return false
	}
	if f.onSubmit != nil {
		f.onSubmit(f.Values())
	}
	return true
}

// Cancel invokes OnCancel if registered.
func (f *Form) Cancel() {
	if f.onCancel != nil {
		f.onCancel()
	}
}

func (f *Form) totalSlots() int { return len(f.fields) + 2 }

func (f *Form) syncFieldFocus() {
	for i, fld := range f.fields {
		if f.Focused() && i == f.focusedIndex {
			fld.Focus()
		} else {
			fld.Blur()
		}
	}
}

func (f *Form) Focus() {
	f.BaseComponent.Focus()
	f.syncFieldFocus()
}

func (f *Form) Blur() {
	f.BaseComponent.Blur()
	f.syncFieldFocus()
}

func (f *Form) moveFocus(delta int) {
	total := f.totalSlots()
	if total == 0 {
		return
	}
	for step := 1; step <= total; step++ {
		next := (f.focusedIndex + delta*step + total*2) % total
		if next < len(f.fields) && f.fields[next].Disabled() {
			continue
		}
		f.focusedIndex = next
		f.syncFieldFocus()
		f.MarkDirty()
		return
	}
}

// HandleInput routes keys to the active field (honoring WantsKey), navigates
// between fields and Submit/Cancel buttons, and handles submission/cancellation.
func (f *Form) HandleInput(ev tui.InputEvent) bool {
	if f.focusedIndex >= 0 && f.focusedIndex < len(f.fields) {
		active := f.fields[f.focusedIndex]
		if active.WantsKey(ev) {
			if active.HandleInput(ev) {
				f.MarkDirty()
				return true
			}
		}
	}

	if ev.Type == tui.EventKey {
		switch ev.Key {
		case "tab":
			if ev.Shift {
				f.moveFocus(-1)
			} else {
				f.moveFocus(1)
			}
			return true
		case "escape":
			f.Cancel()
			return true
		}

		// Submit / Cancel button slots.
		if f.focusedIndex == len(f.fields) {
			switch ev.Key {
			case "enter", "space", " ":
				f.Submit()
				return true
			case "right":
				f.moveFocus(1)
				return true
			case "left", "up":
				f.moveFocus(-1)
				return true
			}
			return false
		}
		if f.focusedIndex == len(f.fields)+1 {
			switch ev.Key {
			case "enter", "space", " ":
				f.Cancel()
				return true
			case "left", "up":
				f.moveFocus(-1)
				return true
			case "right", "down":
				f.moveFocus(1)
				return true
			}
			return false
		}
	}

	// Delegate to active field.
	if f.focusedIndex >= 0 && f.focusedIndex < len(f.fields) {
		active := f.fields[f.focusedIndex]
		if active.HandleInput(ev) {
			f.MarkDirty()
			return true
		}
	}

	if ev.Type == tui.EventKey {
		switch ev.Key {
		case "down":
			f.moveFocus(1)
			return true
		case "up":
			f.moveFocus(-1)
			return true
		case "enter":
			if f.focusedIndex < len(f.fields)-1 {
				f.moveFocus(1)
			} else {
				f.Submit()
			}
			return true
		}
	}

	return false
}

// Render returns an exact Size().Width × Size().Height frame.
func (f *Form) Render() string {
	defer f.MarkClean()
	sz := f.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}

	caps := f.theme.ColorCapabilities()
	colors := f.theme.CurrentTheme().Colors
	border := boolDef(f.options.ShowBorder, true) && f.options.BorderStyle != tui.BorderNone && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}
	contentW := max(1, innerW-2)

	labelW := 0
	if boolDef(f.options.ShowLabels, true) && f.options.LabelPosition == "left" {
		for _, fld := range f.fields {
			lw := tui.VisibleLength(fld.Label())
			if fld.Required() {
				lw += 2
			}
			if lw > labelW {
				labelW = lw
			}
		}
		labelW = min(labelW+1, contentW/2)
	}

	var body []string
	for i, fld := range f.fields {
		isFocused := f.Focused() && i == f.focusedIndex
		lbl := fld.Label()
		if fld.Required() {
			lbl += " *"
		}
		if boolDef(f.options.ShowLabels, true) && f.options.LabelPosition == "top" {
			lLine := tui.Truncate(lbl, contentW, "…")
			if isFocused && caps > 0 {
				lLine = tui.Bold() + tui.SetForegroundColor(colors.Focus) + lLine + tui.Reset()
			}
			body = append(body, " "+lLine)
			for _, fl := range fld.RenderField(contentW, isFocused) {
				body = append(body, " "+fl)
			}
		} else {
			fieldW := max(4, contentW-labelW)
			rendered := fld.RenderField(fieldW, isFocused)
			prefix := strings.Repeat(" ", labelW)
			if boolDef(f.options.ShowLabels, true) {
				prefix = tui.Fit(lbl, labelW)
				if isFocused && caps > 0 {
					prefix = tui.Bold() + tui.SetForegroundColor(colors.Focus) + prefix + tui.Reset()
				}
			}
			for rIdx, fl := range rendered {
				if rIdx == 0 {
					body = append(body, " "+prefix+fl)
				} else {
					body = append(body, " "+strings.Repeat(" ", labelW)+fl)
				}
			}
		}
		if errMsg := fld.Error(); errMsg != "" {
			errLine := tui.Truncate("! "+errMsg, contentW, "…")
			if caps > 0 {
				errLine = tui.SetForegroundColor(colors.Error) + errLine + tui.Reset()
			}
			body = append(body, " "+errLine)
		}
	}

	body = append(body, "")

	// Action buttons row.
	submitRaw := "[ " + f.options.SubmitText + " ]"
	cancelRaw := "[ " + f.options.CancelText + " ]"
	if f.Focused() && f.focusedIndex == len(f.fields) {
		if caps > 0 {
			submitRaw = tui.Bold() + tui.SetBackgroundColor(colors.Primary) + tui.SetForegroundColor(colors.SelectionText) + submitRaw + tui.Reset()
		} else {
			submitRaw = tui.Reverse() + submitRaw + tui.Reset()
		}
	}
	if f.Focused() && f.focusedIndex == len(f.fields)+1 {
		if caps > 0 {
			cancelRaw = tui.Bold() + tui.SetBackgroundColor(colors.Error) + tui.SetForegroundColor(colors.SelectionText) + cancelRaw + tui.Reset()
		} else {
			cancelRaw = tui.Reverse() + cancelRaw + tui.Reset()
		}
	}
	body = append(body, " "+submitRaw+"  "+cancelRaw)

	var lines []string
	if border {
		chars := f.theme.EffectiveBorderChars(f.options.BorderStyle)
		bStart, bEnd := "", ""
		if caps > 0 {
			col := colors.Border
			if f.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if f.options.Title != "" && innerW >= 2 {
			t := tui.Truncate(" "+f.options.Title+" ", innerW, "")
			tw := tui.VisibleLength(t)
			padL := 1
			if innerW <= tw {
				padL = 0
			}
			padR := max(0, innerW-padL-tw)
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)
		bodyH := h - 2
		for r := 0; r < bodyH; r++ {
			row := ""
			if r < len(body) {
				row = body[r]
			}
			lines = append(lines, bStart+chars.Vertical+bEnd+tui.Fit(row, innerW)+bStart+chars.Vertical+bEnd)
		}
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	} else {
		lines = body
	}

	return tui.FitFrame(lines, w, h)
}
