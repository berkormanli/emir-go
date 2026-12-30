package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/berkormanli/emir-go/tui"
)

func main() {
	app := tui.New("emir-tui-demo", "0.1.0", "Interactive Phase 1 TUI demo", tui.Options{
		RenderMode:      tui.RenderDiff,
		Mouse:           true,
		RefreshInterval: 80 * time.Millisecond,
	})

	title := tui.NewTextWithOptions("title", tui.TextOptions{
		Text:  "emir-go Phase 1 Demo",
		Bold:  true,
		Align: tui.TextAlignCenter,
	})

	status := tui.NewText("status", "Press Tab to switch focus, Enter/Space on buttons, q or Esc to quit.")

	progress := tui.NewProgressBar("progress", tui.ProgressBarOptions{
		Label:          "Build progress",
		ShowValue:      true,
		Total:          100,
		Width:          40,
		Style:          tui.ProgressStyleBar,
		ShowPercentage: tui.BoolPtr(true),
	})
	progress.SetProgress(30)

	spinner := tui.NewSpinner("spinner", tui.SpinnerOptions{
		Label:       "Watching for changes...",
		Style:       tui.SpinnerDots,
		ShowElapsed: true,
		AutoStart:   true,
	})
	defer spinner.Destroy()

	btnAdvance := tui.NewButtonWithOptions("advance", tui.ButtonOptions{
		Label:   "+10% Progress",
		Variant: tui.ButtonPrimary,
		OnPress: func() {
			progress.Increment(10)
			if progress.Progress() >= 100 {
				spinner.Succeed("Build complete!")
			}
			status.SetText(fmt.Sprintf("Progress: %.0f / %.0f", progress.Progress(), progress.Total()))
			app.RequestRender()
		},
	})

	btnReset := tui.NewButtonWithOptions("reset", tui.ButtonOptions{
		Label:   "Reset",
		Variant: tui.ButtonSecondary,
		OnPress: func() {
			progress.SetProgress(0)
			spinner.Start("Watching for changes...")
			status.SetText("Reset progress to 0.")
			app.RequestRender()
		},
	})

	btnQuit := tui.NewButtonWithOptions("quit", tui.ButtonOptions{
		Label:   "Quit",
		Variant: tui.ButtonDanger,
		OnPress: app.Stop,
	})

	actions := tui.NewFlex("actions", tui.FlexOptions{
		Direction:      tui.FlexRow,
		Gap:            2,
		AlignItems:     tui.AlignItemsCenter,
		JustifyContent: tui.JustifyStart,
	})
	actions.AddFlexItem(tui.FlexItem{Component: btnAdvance})
	actions.AddFlexItem(tui.FlexItem{Component: btnReset})
	actions.AddFlexItem(tui.FlexItem{Component: btnQuit})

	hints := tui.NewKeyHints("hints", tui.KeyHintsOptions{
		Hints: []tui.KeyHint{
			{Key: "Tab", Label: "Focus", Priority: 10},
			{Key: "Enter", Label: "Press", Priority: 10},
			{Key: "q", Label: "Quit", Priority: 8},
			{Key: "Esc", Label: "Exit", Priority: 5},
		},
		KeyStyle: "pill",
	})

	root := tui.NewFlex("root", tui.FlexOptions{
		BoxOptions: tui.BoxOptions{
			Border:      true,
			BorderStyle: tui.BorderRounded,
			Title:       "emir-go",
			Padding:     tui.InsetsAll(1),
		},
		Direction:  tui.FlexColumn,
		Gap:        1,
		AlignItems: tui.AlignItemsStretch,
	})
	root.AddFlexItem(tui.FlexItem{Component: title})
	root.AddFlexItem(tui.FlexItem{Component: status})
	root.AddFlexItem(tui.FlexItem{Component: progress})
	root.AddFlexItem(tui.FlexItem{Component: spinner})
	root.AddFlexItem(tui.FlexItem{Component: actions})
	root.AddFlexItem(tui.FlexItem{Component: tui.NewBox("spacer"), FlexGrow: 1})
	root.AddFlexItem(tui.FlexItem{Component: hints})

	app.OnKey("q", func(tui.InputEvent) bool {
		app.Stop()
		return true
	})

	app.SetRootComponent(root)
	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
