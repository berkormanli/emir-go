package hybrid

import (
	"context"

	"github.com/berkormanli/emir-go/forms"
	"github.com/berkormanli/emir-go/tui"
	"github.com/berkormanli/emir-go/widgets"
)

type baseTUICommand struct {
	name        string
	description string
}

func (b baseTUICommand) Name() string        { return b.name }
func (b baseTUICommand) Description() string { return b.description }

// ---------------------------------------------------------------------------
// MenuCommand
// ---------------------------------------------------------------------------

// MenuCommand opens an interactive widgets.Menu and runs OnSelect after the TUI exits.
type MenuCommand struct {
	baseTUICommand
	Title    string
	Items    []widgets.MenuItem
	OnSelect func(item widgets.MenuItem, hctx *Context) error
}

// NewMenuCommand creates a MenuCommand.
func NewMenuCommand(name, description string, items []widgets.MenuItem, onSelect func(widgets.MenuItem, *Context) error) *MenuCommand {
	return &MenuCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Title:          description,
		Items:          items,
		OnSelect:       onSelect,
	}
}

func (c *MenuCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	app := hctx.CreateTUI(c.name)
	var selected *widgets.MenuItem
	menu := widgets.NewMenu("command-menu", c.Items, widgets.MenuOptions{
		Title:      c.Title,
		ShowBorder: tui.BoolPtr(true),
	})
	menu.SetOnSelect(func(it widgets.MenuItem) {
		copyIt := it
		selected = &copyIt
		app.Stop()
	})
	menu.SetOnCancel(app.Stop)

	app.SetRootComponent(menu)
	if err := app.Run(ctx); err != nil {
		return err
	}
	if selected != nil && c.OnSelect != nil {
		return c.OnSelect(*selected, hctx)
	}
	return nil
}

// ---------------------------------------------------------------------------
// FormCommand
// ---------------------------------------------------------------------------

// FormCommand opens an interactive forms.Form and runs OnSubmit after the TUI exits.
type FormCommand struct {
	baseTUICommand
	Title    string
	Fields   []forms.Field
	OnSubmit func(data forms.FormData, hctx *Context) error
}

// NewFormCommand creates a FormCommand.
func NewFormCommand(name, description string, fields []forms.Field, onSubmit func(forms.FormData, *Context) error) *FormCommand {
	return &FormCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Title:          description,
		Fields:         fields,
		OnSubmit:       onSubmit,
	}
}

func (c *FormCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	app := hctx.CreateTUI(c.name, tui.Options{ExitOnEscape: tui.BoolPtr(false)})
	var submitted forms.FormData
	form := forms.NewForm("command-form", c.Fields, forms.FormOptions{
		Title:      c.Title,
		ShowBorder: tui.BoolPtr(true),
		SubmitText: "Submit",
		CancelText: "Cancel",
	})
	form.SetOnSubmit(func(data forms.FormData) {
		submitted = data
		app.Stop()
	})
	form.SetOnCancel(app.Stop)

	app.SetRootComponent(form)
	if err := app.Run(ctx); err != nil {
		return err
	}
	if submitted != nil && c.OnSubmit != nil {
		return c.OnSubmit(submitted, hctx)
	}
	return nil
}

// ---------------------------------------------------------------------------
// TableCommand
// ---------------------------------------------------------------------------

// TableCommand displays rows in an interactive widgets.Table.
type TableCommand struct {
	baseTUICommand
	Columns  []widgets.TableColumn
	Rows     func(hctx *Context) []map[string]any
	OnSelect func(row map[string]any, index int, hctx *Context) error
}

// NewTableCommand creates a TableCommand.
func NewTableCommand(name, description string, cols []widgets.TableColumn, rows func(*Context) []map[string]any, onSelect func(map[string]any, int, *Context) error) *TableCommand {
	return &TableCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Columns:        cols,
		Rows:           rows,
		OnSelect:       onSelect,
	}
}

func (c *TableCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	app := hctx.CreateTUI(c.name)
	var rows []map[string]any
	if c.Rows != nil {
		rows = c.Rows(hctx)
	}
	var chosen map[string]any
	chosenIdx := -1
	tbl := widgets.NewTable("command-table", c.Columns, rows, widgets.TableOptions{
		Selectable: true,
	})
	tbl.SetOnSelect(func(row map[string]any, idx int) {
		chosen = row
		chosenIdx = idx
		app.Stop()
	})
	app.OnKey("q", func(tui.InputEvent) bool {
		app.Stop()
		return true
	})

	app.SetRootComponent(tbl, tui.RootOptions{Fill: tui.BoolPtr(true)})
	if err := app.Run(ctx); err != nil {
		return err
	}
	if chosen != nil && c.OnSelect != nil {
		return c.OnSelect(chosen, chosenIdx, hctx)
	}
	return nil
}

// ---------------------------------------------------------------------------
// ProgressCommand
// ---------------------------------------------------------------------------

// ProgressCommand runs Work in a goroutine while showing a live tui.ProgressBar.
type ProgressCommand struct {
	baseTUICommand
	Label string
	Total float64
	Work  func(ctx context.Context, update func(progress float64, label string), hctx *Context) error
}

// NewProgressCommand creates a ProgressCommand.
func NewProgressCommand(name, description, label string, total float64, work func(context.Context, func(float64, string), *Context) error) *ProgressCommand {
	if total <= 0 {
		total = 100
	}
	return &ProgressCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Label:          label,
		Total:          total,
		Work:           work,
	}
}

func (c *ProgressCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	app := hctx.CreateTUI(c.name)
	pb := tui.NewProgressBar("command-progress", tui.ProgressBarOptions{
		Label: c.Label,
		Total: c.Total,
		Width: 50,
	})
	app.SetRootComponent(pb)

	var workErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer app.Stop()
		if c.Work != nil {
			workErr = c.Work(ctx, func(progress float64, label string) {
				pb.SetProgress(progress)
				if label != "" {
					pb.SetLabel(label)
				}
				app.RequestRender()
			}, hctx)
		}
	}()

	err := app.Run(ctx)
	<-done
	if workErr != nil {
		return workErr
	}
	return err
}

// ---------------------------------------------------------------------------
// ConfirmCommand
// ---------------------------------------------------------------------------

// ConfirmCommand shows a Yes/No widgets.Dialog and calls OnResult after the TUI exits.
type ConfirmCommand struct {
	baseTUICommand
	Title    string
	Message  string
	OnResult func(confirmed bool, hctx *Context) error
}

// NewConfirmCommand creates a ConfirmCommand.
func NewConfirmCommand(name, description, title, message string, onResult func(bool, *Context) error) *ConfirmCommand {
	return &ConfirmCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Title:          title,
		Message:        message,
		OnResult:       onResult,
	}
}

func (c *ConfirmCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	app := hctx.CreateTUI(c.name)
	confirmed := false
	resolved := false
	dlg := widgets.NewConfirmDialog("command-confirm", c.Title, c.Message)
	dlg.SetOnResult(func(res widgets.DialogResult) {
		resolved = true
		if b, ok := res.Value.(bool); ok && b && !res.Cancelled {
			confirmed = true
		}
		app.Stop()
	})
	dlg.Show()

	app.SetRootComponent(dlg)
	if err := app.Run(ctx); err != nil {
		return err
	}
	if resolved && c.OnResult != nil {
		return c.OnResult(confirmed, hctx)
	}
	return nil
}

// ---------------------------------------------------------------------------
// WizardCommand
// ---------------------------------------------------------------------------

// WizardStep defines one step of a multi-step WizardCommand.
type WizardStep struct {
	Title  string
	Fields []forms.Field
}

// WizardCommand guides the user through a sequence of form steps with Next,
// Back/Cancel, and aggregated results returned to OnComplete after TUI exit.
type WizardCommand struct {
	baseTUICommand
	Steps      []WizardStep
	OnComplete func(data forms.FormData, hctx *Context) error
}

// NewWizardCommand creates a WizardCommand.
func NewWizardCommand(name, description string, steps []WizardStep, onComplete func(forms.FormData, *Context) error) *WizardCommand {
	return &WizardCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Steps:          steps,
		OnComplete:     onComplete,
	}
}

func (c *WizardCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	if len(c.Steps) == 0 {
		return nil
	}
	app := hctx.CreateTUI(c.name, tui.Options{ExitOnEscape: tui.BoolPtr(false)})
	collected := make(forms.FormData)
	completed := false
	stepIdx := 0

	var showStep func()
	showStep = func() {
		step := c.Steps[stepIdx]
		submitText := "Next"
		if stepIdx == len(c.Steps)-1 {
			submitText = "Finish"
		}
		cancelText := "Cancel"
		if stepIdx > 0 {
			cancelText = "Back"
		}
		form := forms.NewForm("wizard-step", step.Fields, forms.FormOptions{
			Title:      step.Title,
			ShowBorder: tui.BoolPtr(true),
			SubmitText: submitText,
			CancelText: cancelText,
		})
		form.SetOnSubmit(func(data forms.FormData) {
			for k, v := range data {
				collected[k] = v
			}
			if stepIdx == len(c.Steps)-1 {
				completed = true
				app.Stop()
				return
			}
			stepIdx++
			showStep()
		})
		form.SetOnCancel(func() {
			if stepIdx > 0 {
				stepIdx--
				showStep()
				return
			}
			app.Stop()
		})
		app.SetRootComponent(form)
	}

	showStep()
	if err := app.Run(ctx); err != nil {
		return err
	}
	if completed && c.OnComplete != nil {
		return c.OnComplete(collected, hctx)
	}
	return nil
}

// ---------------------------------------------------------------------------
// FileSelectorCommand
// ---------------------------------------------------------------------------

// FileSelectorCommand opens an interactive widgets.FilePicker and invokes
// OnSelect with the chosen entry after the TUI exits.
type FileSelectorCommand struct {
	baseTUICommand
	Options  widgets.FilePickerOptions
	OnSelect func(entry widgets.FileEntry, hctx *Context) error
}

// NewFileSelectorCommand creates a FileSelectorCommand.
func NewFileSelectorCommand(name, description string, opts widgets.FilePickerOptions, onSelect func(widgets.FileEntry, *Context) error) *FileSelectorCommand {
	return &FileSelectorCommand{
		baseTUICommand: baseTUICommand{name: name, description: description},
		Options:        opts,
		OnSelect:       onSelect,
	}
}

func (c *FileSelectorCommand) Execute(ctx context.Context, _ []string, hctx *Context) error {
	app := hctx.CreateTUI(c.name)
	var chosen *widgets.FileEntry
	opts := c.Options
	if opts.Title == "" {
		opts.Title = c.description
	}
	opts.OnSelect = func(e widgets.FileEntry) {
		copyEntry := e
		chosen = &copyEntry
		app.Stop()
	}
	fp := widgets.NewFilePicker("command-file-picker", opts)
	app.SetRootComponent(fp, tui.RootOptions{Fill: tui.BoolPtr(true)})
	if err := app.Run(ctx); err != nil {
		return err
	}
	if chosen != nil && c.OnSelect != nil {
		return c.OnSelect(*chosen, hctx)
	}
	return nil
}
