package cli_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/berkormanli/emir-go/cli"
)

func newTestCLI(stdout, stderr *bytes.Buffer, strict bool) *cli.CLI {
	return cli.New("emirtest", "1.2.3", "Test CLI tool", cli.CLIOptions{
		StrictOptions: strict,
		Stdout:        stdout,
		Stderr:        stderr,
	})
}

func TestVersionAndHelp(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		contains string
	}{
		{"no args shows help", nil, "Usage: <command> [options]"},
		{"-h shows help", []string{"-h"}, "Global Options:"},
		{"--help shows help", []string{"--help"}, "emirtest: Test CLI tool"},
		{"-v shows version", []string{"-v"}, "emirtest v1.2.3"},
		{"--version shows version", []string{"--version"}, "emirtest v1.2.3"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			app := newTestCLI(&out, &errBuf, false)
			app.AddCommand(cli.NewCommand("run", "Run a job", nil))
			if err := app.Parse(context.Background(), tc.args); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(out.String(), tc.contains) {
				t.Fatalf("expected stdout containing %q, got %q", tc.contains, out.String())
			}
		})
	}
}

func TestFlagsAndPassthrough(t *testing.T) {
	type ctxKey string
	var gotArgs []string
	var gotOpts cli.Values
	var gotCtxVal any

	var out, errBuf bytes.Buffer
	app := newTestCLI(&out, &errBuf, false)
	app.AddGlobalOption(cli.Option{Short: "q", Long: "quiet", Description: "Quiet mode"})
	app.AddGlobalOption(cli.Option{Short: "c", Long: "config", Description: "Config path", HasValue: true, Default: "default.json"})

	build := cli.NewCommand("build", "Build project", func(ctx context.Context, args []string, opts cli.Values) error {
		gotArgs = args
		gotOpts = opts
		gotCtxVal = ctx.Value(ctxKey("trace"))
		return nil
	}).
		AddOption(cli.Option{Short: "w", Long: "watch", Description: "Watch files"}).
		AddOption(cli.Option{Short: "a", Long: "all", Description: "Build all"}).
		AddOption(cli.Option{Short: "o", Long: "out", Description: "Output dir", HasValue: true, Default: "bin"}).
		AddOption(cli.Option{Short: "t", Long: "tag", Description: "Tag", HasValue: true, Multiple: true}).
		AddOption(cli.Option{Long: "cache", Description: "Enable cache", Default: true}).
		AddOption(cli.Option{Long: "color", Description: "Enable color", Default: true})

	app.AddCommand(build)

	ctx := context.WithValue(context.Background(), ctxKey("trace"), "abc-123")
	args := []string{
		"-q", "--config=prod.json",
		"build",
		"-wa", "-odist",
		"--tag=v1", "-t", "latest",
		"--no-cache",
		"--color=false",
		"src",
		"--", "-h", "--not-a-flag", "tail",
	}

	if err := app.Parse(ctx, args); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotCtxVal != "abc-123" {
		t.Fatalf("context value mismatch: got %v", gotCtxVal)
	}
	wantArgs := []string{"src", "-h", "--not-a-flag", "tail"}
	if !slices.Equal(gotArgs, wantArgs) {
		t.Fatalf("args mismatch: got %v, want %v", gotArgs, wantArgs)
	}
	if !gotOpts.Bool("quiet") {
		t.Fatalf("expected quiet=true")
	}
	if gotOpts.String("config") != "prod.json" {
		t.Fatalf("expected config=prod.json, got %q", gotOpts.String("config"))
	}
	if !gotOpts.Bool("watch") || !gotOpts.Bool("all") {
		t.Fatalf("expected watch=true and all=true")
	}
	if gotOpts.String("out") != "dist" {
		t.Fatalf("expected out=dist, got %q", gotOpts.String("out"))
	}
	wantTags := []string{"v1", "latest"}
	if !slices.Equal(gotOpts.Strings("tag"), wantTags) {
		t.Fatalf("tags mismatch: got %v, want %v", gotOpts.Strings("tag"), wantTags)
	}
	if gotOpts.Bool("cache") {
		t.Fatalf("expected cache=false via --no-cache")
	}
	if gotOpts.Bool("color") {
		t.Fatalf("expected color=false via --color=false")
	}
	if !app.GlobalOptionValues().Bool("quiet") {
		t.Fatalf("expected global quiet=true")
	}
}

func TestShortCombinedWithSpaceValue(t *testing.T) {
	var gotOut string
	var gotWatch bool
	var out, errBuf bytes.Buffer
	app := newTestCLI(&out, &errBuf, true)
	app.AddCommand(cli.NewCommand("run", "Run", func(_ context.Context, _ []string, opts cli.Values) error {
		gotWatch = opts.Bool("watch")
		gotOut = opts.String("out")
		return nil
	}).
		AddOption(cli.Option{Short: "w", Long: "watch", Description: "Watch"}).
		AddOption(cli.Option{Short: "o", Long: "out", Description: "Out", HasValue: true}))

	if err := app.Parse(context.Background(), []string{"run", "-wo", "dist"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !gotWatch || gotOut != "dist" {
		t.Fatalf("got watch=%v out=%q, want true dist", gotWatch, gotOut)
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		name    string
		strict  bool
		args    []string
		wantErr string
	}{
		{"unknown command", false, []string{"nope"}, "Unknown command: nope"},
		{"unknown long flag strict", true, []string{"deploy", "--bogus"}, "Unknown option: --bogus"},
		{"unknown short flag strict", true, []string{"deploy", "-x"}, "Unknown option: -x"},
		{"unknown no-flag strict", true, []string{"deploy", "--no-nope"}, "Unknown option: --no-nope"},
		{"missing required option", false, []string{"deploy"}, "Missing required option: --env"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			app := newTestCLI(&out, &errBuf, tc.strict)
			app.AddCommand(cli.NewCommand("deploy", "Deploy app", func(_ context.Context, _ []string, _ cli.Values) error {
				return nil
			}).AddOption(cli.Option{Long: "env", Description: "Environment", HasValue: true, Required: true}))

			err := app.Parse(context.Background(), tc.args)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

func TestCommandOptionPrecedenceAndHelp(t *testing.T) {
	var gotTag string
	var out, errBuf bytes.Buffer
	app := newTestCLI(&out, &errBuf, false)
	app.AddGlobalOption(cli.Option{Short: "t", Long: "tag", Description: "Global tag", HasValue: true, Default: "global"})
	app.AddCommand(cli.NewCommand("info", "Show info", func(_ context.Context, _ []string, opts cli.Values) error {
		gotTag = opts.String("tag")
		return nil
	}).AddOption(cli.Option{Short: "t", Long: "tag", Description: "Cmd tag", HasValue: true, Default: "local"}))

	if err := app.Parse(context.Background(), []string{"info", "--help"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "Cmd tag") {
		t.Fatalf("expected command help, got %q", out.String())
	}

	out.Reset()
	if err := app.Parse(context.Background(), []string{"info"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotTag != "local" {
		t.Fatalf("expected command default local, got %q", gotTag)
	}
}
