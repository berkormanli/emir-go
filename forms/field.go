// Package forms provides validated terminal form fields and a Form container
// built on emir-go's tui package.
package forms

import (
	"fmt"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// FieldType identifies the kind of form control.
type FieldType string

const (
	FieldText         FieldType = "text"
	FieldPassword     FieldType = "password"
	FieldNumber       FieldType = "number"
	FieldSelect       FieldType = "select"
	FieldCheckbox     FieldType = "checkbox"
	FieldTextArea     FieldType = "textarea"
	FieldMultiSelect  FieldType = "multiselect"
	FieldAutocomplete FieldType = "autocomplete"
	FieldDate         FieldType = "date"
	FieldColor        FieldType = "color"
)

// ValidationRule defines a custom validation predicate and error message.
type ValidationRule struct {
	Validate func(value any) bool
	Message  string
}

// Field is the interface implemented by every control hosted in a Form.
type Field interface {
	Name() string
	Label() string
	Type() FieldType
	Value() any
	SetValue(any)
	Required() bool
	Disabled() bool
	SetDisabled(bool)
	Focused() bool
	Focus()
	Blur()
	Error() string
	Validate() tui.ValidationState
	HandleInput(tui.InputEvent) bool
	// WantsKey returns true when the field needs keys that Form normally handles
	// itself (e.g. Enter/Escape/Up/Down while a Select dropdown is open).
	WantsKey(tui.InputEvent) bool
	// RenderField returns lines representing the field at the given width.
	RenderField(width int, focused bool) []string
	RenderHeight() int
}

// BaseField holds state and default behavior shared across form fields.
type BaseField struct {
	name        string
	label       string
	fieldType   FieldType
	value       any
	placeholder string
	required    bool
	disabled    bool
	focused     bool
	errMsg      string
	rules       []ValidationRule
	onChange    func(any)
}

// NewBaseField initializes a BaseField.
func NewBaseField(name, label string, fieldType FieldType, initial any, required bool, placeholder string, rules []ValidationRule) BaseField {
	return BaseField{
		name:        name,
		label:       label,
		fieldType:   fieldType,
		value:       initial,
		placeholder: placeholder,
		required:    required,
		rules:       rules,
	}
}

func (b *BaseField) Name() string        { return b.name }
func (b *BaseField) Label() string       { return b.label }
func (b *BaseField) Type() FieldType     { return b.fieldType }
func (b *BaseField) Value() any          { return b.value }
func (b *BaseField) SetValue(v any)      { b.value = v; b.errMsg = "" }
func (b *BaseField) Required() bool      { return b.required }
func (b *BaseField) Disabled() bool      { return b.disabled }
func (b *BaseField) SetDisabled(d bool)  { b.disabled = d; if d { b.focused = false } }
func (b *BaseField) Focused() bool       { return b.focused }
func (b *BaseField) Focus()              { b.focused = true }
func (b *BaseField) Blur()               { b.focused = false }
func (b *BaseField) Error() string       { return b.errMsg }
func (b *BaseField) SetError(msg string) { b.errMsg = msg }
func (b *BaseField) SetOnChange(fn func(any)) {
	b.onChange = fn
}
func (b *BaseField) WantsKey(tui.InputEvent) bool { return false }
func (b *BaseField) RenderHeight() int            { return 1 }

func (b *BaseField) notifyChange() {
	if b.onChange != nil {
		b.onChange(b.value)
	}
}

// Validate checks Required and all custom ValidationRules.
func (b *BaseField) Validate() tui.ValidationState {
	var errs []string
	if b.required && isEmptyValue(b.value) {
		errs = append(errs, fmt.Sprintf("%s is required", b.label))
	}
	for _, r := range b.rules {
		if r.Validate != nil && !r.Validate(b.value) {
			errs = append(errs, r.Message)
		}
	}
	if len(errs) > 0 {
		b.errMsg = errs[0]
		return tui.ValidationState{Valid: false, Errors: errs}
	}
	b.errMsg = ""
	return tui.ValidationState{Valid: true}
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) == ""
	case bool:
		return false
	default:
		return false
	}
}
