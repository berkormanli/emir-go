package hybrid_test

import (
	"bytes"
	"context"
	"sync"
	"testing"

	"github.com/berkormanli/emir-go/cli"
	"github.com/berkormanli/emir-go/hybrid"
	"github.com/berkormanli/emir-go/widgets"
)

type stubTUICommand struct {
	name   string
	desc   string
	called bool
	args   []string
	mode   hybrid.CLIMode
}

func (s *stubTUICommand) Name() string        { return s.name }
func (s *stubTUICommand) Description() string { return s.desc }
func (s *stubTUICommand) Execute(_ context.Context, args []string, hctx *hybrid.Context) error {
	s.called = true
	s.args = args
	s.mode = hctx.Mode
	hctx.State.Set("last", "tui")
	return nil
}

func TestStateConcurrencyAndGetAs(t *testing.T) {
	s := hybrid.NewState()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			s.Set("k", n)
			_, _ = hybrid.GetAs[int](s, "k")
			_ = s.Keys()
		}(i)
	}
	wg.Wait()

	s.Set("name", "emir")
	v, ok := hybrid.GetAs[string](s, "name")
	if !ok || v != "emir" {
		t.Fatalf("GetAs string = %q %v", v, ok)
	}
	if _, ok := hybrid.GetAs[int](s, "name"); ok {
		t.Fatal("expected GetAs type mismatch to return false")
	}
}

func TestHybridCLIDispatchAndFallback(t *testing.T) {
	var out, errBuf bytes.Buffer
	app := hybrid.New("tool", "0.2.0", "Hybrid test", hybrid.Options{
		CLIOptions: cli.CLIOptions{Stdout: &out, Stderr: &errBuf},
	})

	cliCalled := false
	cmd := cli.NewCommand("greet", "Greet", func(_ context.Context, args []string, _ cli.Values) error {
		cliCalled = true
		app.SetStateValue("last", "cli")
		return nil
	})
	tuiCmd := &stubTUICommand{name: "greet", desc: "Greet interactively"}
	app.AddHybridCommand(cmd, tuiCmd)

	// Non-TTY with -i must fall back to CLI handler.
	app.SetTTYCheck(func() bool { return false })
	if err := app.Parse(context.Background(), []string{"-i", "greet", "Ada"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cliCalled || tuiCmd.called {
		t.Fatalf("expected CLI fallback (cli=%v tui=%v)", cliCalled, tuiCmd.called)
	}
	if v, _ := hybrid.GetAs[string](app.State(), "last"); v != "cli" {
		t.Fatalf("expected state last=cli, got %q", v)
	}

	// Stubbed TTY with -i runs TUICommand and shares state.
	cliCalled = false
	app.SetTTYCheck(func() bool { return true })
	if err := app.Parse(context.Background(), []string{"greet", "--interactive", "Grace"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !tuiCmd.called || cliCalled || tuiCmd.mode != hybrid.ModeTUI {
		t.Fatalf("expected TUI dispatch (cli=%v tui=%v mode=%s)", cliCalled, tuiCmd.called, tuiCmd.mode)
	}
	if v, _ := hybrid.GetAs[string](app.State(), "last"); v != "tui" {
		t.Fatalf("expected state last=tui, got %q", v)
	}

	// ModeAuto runs TUI when TTY is true.
	tuiCmd.called = false
	app.SetMode(hybrid.ModeAuto)
	if err := app.Parse(context.Background(), []string{"greet"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !tuiCmd.called {
		t.Fatal("expected ModeAuto to dispatch TUICommand on TTY")
	}

	fsCmd := hybrid.NewFileSelectorCommand("pick", "Pick a file", widgets.FilePickerOptions{
		Extensions: []string{".go"},
	}, nil)
	if fsCmd.Name() != "pick" || fsCmd.Description() != "Pick a file" {
		t.Fatalf("unexpected FileSelectorCommand metadata: %s / %s", fsCmd.Name(), fsCmd.Description())
	}
}
