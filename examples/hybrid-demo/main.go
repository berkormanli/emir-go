package main

import (
	"context"
	"fmt"
	"os"

	"github.com/berkormanli/emir-go/cli"
	"github.com/berkormanli/emir-go/forms"
	"github.com/berkormanli/emir-go/hybrid"
	"github.com/berkormanli/emir-go/widgets"
)

type task struct {
	Title    string
	Priority string
	Done     bool
}

func getTasks(s *hybrid.State) []task {
	tasks, _ := hybrid.GetAs[[]task](s, "tasks")
	return tasks
}

func main() {
	app := hybrid.New("tasks", "0.2.0", "Hybrid CLI + TUI task manager demo")
	app.SetStateValue("tasks", []task{
		{Title: "Scaffold Phase 1", Priority: "high", Done: true},
		{Title: "Ship Phase 2", Priority: "high", Done: false},
	})

	// add: CLI command + FormCommand
	addCLI := cli.NewCommand("add", "Add a task", func(_ context.Context, args []string, opts cli.Values) error {
		if len(args) == 0 {
			return fmt.Errorf("usage: tasks add <title> [--priority high|normal|low]")
		}
		tasks := append(getTasks(app.State()), task{
			Title:    args[0],
			Priority: opts.String("priority"),
		})
		app.SetStateValue("tasks", tasks)
		fmt.Printf("Added task %q (priority=%s, total=%d)\n", args[0], opts.String("priority"), len(tasks))
		return nil
	}).AddOption(cli.Option{
		Short:       "p",
		Long:        "priority",
		Description: "Task priority",
		HasValue:    true,
		Default:     "normal",
	})

	addTUI := hybrid.NewFormCommand("add", "Add a task interactively", []forms.Field{
		forms.NewTextInput("title", "Title", forms.TextInputOptions{Required: true, Placeholder: "Write docs"}),
		forms.NewSelectField("priority", "Priority", []forms.SelectOption{
			{Label: "High", Value: "high"},
			{Label: "Normal", Value: "normal"},
			{Label: "Low", Value: "low"},
		}, forms.SelectFieldOptions{DefaultIndex: 1}),
		forms.NewCheckboxField("done", "Already done"),
	}, func(data forms.FormData, hctx *hybrid.Context) error {
		t := task{
			Title:    fmt.Sprint(data["title"]),
			Priority: fmt.Sprint(data["priority"]),
			Done:     data["done"] == true,
		}
		tasks := append(getTasks(hctx.State), t)
		hctx.State.Set("tasks", tasks)
		fmt.Printf("Added task %q (priority=%s, done=%v, total=%d)\n", t.Title, t.Priority, t.Done, len(tasks))
		return nil
	})
	app.AddHybridCommand(addCLI, addTUI)

	// list: CLI command + TableCommand
	listCLI := cli.NewCommand("list", "List tasks", func(_ context.Context, _ []string, _ cli.Values) error {
		for i, t := range getTasks(app.State()) {
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Printf("%d. [%s] %s (%s)\n", i+1, mark, t.Title, t.Priority)
		}
		return nil
	})
	listTUI := hybrid.NewTableCommand("list", "Browse tasks interactively", []widgets.TableColumn{
		{Key: "title", Header: "Title"},
		{Key: "priority", Header: "Priority", Width: 10},
		{Key: "done", Header: "Done", Width: 6},
	}, func(hctx *hybrid.Context) []map[string]any {
		tasks := getTasks(hctx.State)
		rows := make([]map[string]any, len(tasks))
		for i, t := range tasks {
			rows[i] = map[string]any{"title": t.Title, "priority": t.Priority, "done": t.Done}
		}
		return rows
	}, func(row map[string]any, _ int, _ *hybrid.Context) error {
		fmt.Printf("Selected task: %v\n", row["title"])
		return nil
	})
	app.AddHybridCommand(listCLI, listTUI)

	// clear: CLI command + ConfirmCommand
	clearCLI := cli.NewCommand("clear", "Clear all tasks", func(_ context.Context, _ []string, _ cli.Values) error {
		app.SetStateValue("tasks", []task{})
		fmt.Println("Cleared all tasks.")
		return nil
	})
	clearTUI := hybrid.NewConfirmCommand("clear", "Clear all tasks", "Confirm", "Remove all tasks?", func(ok bool, hctx *hybrid.Context) error {
		if ok {
			hctx.State.Set("tasks", []task{})
			fmt.Println("Cleared all tasks.")
		} else {
			fmt.Println("Cancelled.")
		}
		return nil
	})
	app.AddHybridCommand(clearCLI, clearTUI)

	if err := app.Parse(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
