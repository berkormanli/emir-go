package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/berkormanli/emir-go/cli"
)

func main() {
	app := cli.New("emir-demo", "0.1.0", "Demo CLI built with emir-go")

	greet := cli.NewCommand("greet", "Say hello to someone", func(_ context.Context, args []string, opts cli.Values) error {
		name := "world"
		if len(args) > 0 {
			name = args[0]
		}
		msg := fmt.Sprintf("Hello, %s!", name)
		if opts.Bool("loud") {
			msg = strings.ToUpper(msg)
		}
		fmt.Println(msg)
		return nil
	}).AddOption(cli.Option{
		Short:       "l",
		Long:        "loud",
		Description: "Shout the greeting",
	})

	build := cli.NewCommand("build", "Simulate a build command", func(_ context.Context, args []string, opts cli.Values) error {
		fmt.Printf("target=%s tags=%v args=%v\n", opts.String("out"), opts.Strings("tag"), args)
		return nil
	}).
		AddOption(cli.Option{Short: "o", Long: "out", Description: "Output directory", HasValue: true, Default: "bin"}).
		AddOption(cli.Option{Short: "t", Long: "tag", Description: "Build tag", HasValue: true, Multiple: true})

	app.AddCommand(greet).AddCommand(build)

	if err := app.Parse(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
