// Package cli provides command, option, and argument parsing for building
// command-line applications, mirroring emir's CLI API in idiomatic Go.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Option describes a command-line flag such as `-o, --output <value>`.
type Option struct {
	// Short is a single-letter flag name used as `-x`.
	Short string
	// Long is the long flag name used as `--name` and the key in Values.
	Long string
	// Description is shown in generated help output.
	Description string
	// HasValue reports whether the option consumes a value (`--name value`).
	// Options without a value parse as booleans.
	HasValue bool
	// Default is used when the option is not provided on the command line.
	Default any
	// Required causes Parse to return an error if the option is omitted.
	Required bool
	// Multiple collects repeated occurrences into a []string.
	Multiple bool
}

// CLIOptions configures parsing and output behavior for a CLI application.
type CLIOptions struct {
	// StrictOptions returns an error on unknown flags instead of ignoring them.
	StrictOptions bool
	// Stdout receives help and version output. Defaults to os.Stdout.
	Stdout io.Writer
	// Stderr receives diagnostic error messages. Defaults to os.Stderr.
	Stderr io.Writer
}

// Values holds parsed option values for a command or global flags.
type Values struct {
	data map[string]any
}

// NewValues creates a Values wrapper from a raw map (making a shallow copy).
func NewValues(m map[string]any) Values {
	cp := make(map[string]any, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return Values{data: cp}
}

// Get returns the raw value for key and whether it is present.
func (v Values) Get(key string) (any, bool) {
	if v.data == nil {
		return nil, false
	}
	val, ok := v.data[key]
	return val, ok
}

// Has reports whether key is present in Values.
func (v Values) Has(key string) bool {
	_, ok := v.Get(key)
	return ok
}

// String returns the option value as a string, or "" if absent.
func (v Values) String(key string) string {
	val, ok := v.Get(key)
	if !ok || val == nil {
		return ""
	}
	if s, ok := val.(string); ok {
		return s
	}
	return fmt.Sprint(val)
}

// Bool returns the option value as a bool. Non-bool values return false unless
// they are the string "true".
func (v Values) Bool(key string) bool {
	val, ok := v.Get(key)
	if !ok || val == nil {
		return false
	}
	switch x := val.(type) {
	case bool:
		return x
	case string:
		return x == "true"
	default:
		return false
	}
}

// Strings returns a copy of a multi-value option as []string. If a single
// string value is stored, it returns a one-element slice.
func (v Values) Strings(key string) []string {
	val, ok := v.Get(key)
	if !ok || val == nil {
		return nil
	}
	switch x := val.(type) {
	case []string:
		return slices.Clone(x)
	case string:
		return []string{x}
	default:
		return []string{fmt.Sprint(x)}
	}
}

// Raw returns a shallow copy of the underlying map.
func (v Values) Raw() map[string]any {
	cp := make(map[string]any, len(v.data))
	for k, val := range v.data {
		if s, ok := val.([]string); ok {
			cp[k] = slices.Clone(s)
		} else {
			cp[k] = val
		}
	}
	return cp
}

// Action is the handler executed when a command is invoked.
type Action func(ctx context.Context, args []string, opts Values) error

// Command is a named sub-command registered on a CLI.
type Command struct {
	Name          string
	Description   string
	Action        Action
	Options       []Option
	StrictOptions bool
	args          []string
}

// NewCommand creates a new Command with the given name, description, and action.
func NewCommand(name, description string, action Action) *Command {
	return &Command{
		Name:        name,
		Description: description,
		Action:      action,
	}
}

// AddOption registers an option on the command and returns the command for chaining.
func (c *Command) AddOption(option Option) *Command {
	c.Options = append(c.Options, option)
	return c
}

// Args returns the positional arguments parsed during the last invocation.
func (c *Command) Args() []string {
	return slices.Clone(c.args)
}

// ShowHelp prints usage and options for this command to w.
func (c *Command) ShowHelp(w io.Writer) {
	if w == nil {
		w = os.Stdout
	}
	fmt.Fprintf(w, "%s: %s\n\n", c.Name, c.Description)
	fmt.Fprintf(w, "Usage: %s [options] [arguments]\n", c.Name)
	if len(c.Options) > 0 {
		fmt.Fprintln(w, "\nOptions:")
		for _, opt := range c.Options {
			shortFlag := ""
			if opt.Short != "" {
				shortFlag = "-" + opt.Short + ", "
			}
			valueIndicator := ""
			if opt.HasValue {
				valueIndicator = " <value>"
			}
			defaultText := ""
			if opt.Default != nil {
				defaultText = fmt.Sprintf(" (default: %v)", opt.Default)
			}
			requiredText := ""
			if opt.Required {
				requiredText = " (required)"
			}
			fmt.Fprintf(w, "  %s--%s%s\t\t%s%s%s\n", shortFlag, opt.Long, valueIndicator, opt.Description, defaultText, requiredText)
		}
	}
}

func (c *Command) parseArgs(
	ctx context.Context,
	args []string,
	globalOptions []Option,
	preParsedGlobal map[string]any,
	strict bool,
	stdout io.Writer,
) error {
	flagsAndArgs, passthrough := splitPassthrough(args)

	// Check for help flag before `--` only.
	if slices.Contains(flagsAndArgs, "-h") || slices.Contains(flagsAndArgs, "--help") {
		c.ShowHelp(stdout)
		return nil
	}

	parsedArgs, parsedOptions, errs := c.parseArgsAndOptions(flagsAndArgs, passthrough, globalOptions, preParsedGlobal, strict)
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}

	c.args = parsedArgs
	if c.Action == nil {
		return nil
	}
	return c.Action(ctx, slices.Clone(parsedArgs), Values{data: parsedOptions})
}

func (c *Command) parseArgsAndOptions(
	args []string,
	passthrough []string,
	globalOptions []Option,
	preParsedGlobal map[string]any,
	strict bool,
) ([]string, map[string]any, []string) {
	parsedArgs := make([]string, 0)
	parsedOptions := make(map[string]any)
	var errs []string
	seenMultiple := make(map[string]bool)
	providedKeys := make(map[string]bool, len(preParsedGlobal))

	applyDefault := func(opt Option) {
		if opt.Default != nil {
			if s, ok := opt.Default.([]string); ok {
				parsedOptions[opt.Long] = slices.Clone(s)
			} else {
				parsedOptions[opt.Long] = opt.Default
			}
		}
	}
	for _, opt := range globalOptions {
		applyDefault(opt)
	}
	for _, opt := range c.Options {
		applyDefault(opt)
	}
	for k, v := range preParsedGlobal {
		providedKeys[k] = true
		if s, ok := v.([]string); ok {
			parsedOptions[k] = slices.Clone(s)
			seenMultiple[k] = true
		} else {
			parsedOptions[k] = v
		}
	}

	findOption := func(match func(Option) bool) (Option, bool) {
		for _, opt := range c.Options {
			if match(opt) {
				return opt, true
			}
		}
		for _, opt := range globalOptions {
			if match(opt) {
				return opt, true
			}
		}
		return Option{}, false
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if strings.HasPrefix(arg, "--no-") && len(arg) > 5 {
			name := arg[5:]
			if opt, ok := findOption(func(o Option) bool { return o.Long == name && !o.HasValue }); ok {
				parsedOptions[opt.Long] = false
				providedKeys[opt.Long] = true
				continue
			}
			if strict {
				errs = append(errs, fmt.Sprintf("Unknown option: %s", arg))
			}
			continue
		}

		if strings.HasPrefix(arg, "--") && len(arg) > 2 {
			name, inlineVal, hasEq := strings.Cut(arg[2:], "=")
			opt, ok := findOption(func(o Option) bool { return o.Long == name })
			if ok {
				providedKeys[opt.Long] = true
				if opt.HasValue {
					val := ""
					if hasEq {
						val = inlineVal
					} else if i+1 < len(args) {
						i++
						val = args[i]
					}
					setOptionValue(parsedOptions, opt, val, seenMultiple)
				} else {
					if hasEq {
						parsedOptions[opt.Long] = inlineVal != "false"
					} else {
						parsedOptions[opt.Long] = true
					}
				}
			} else if strict {
				errs = append(errs, fmt.Sprintf("Unknown option: --%s", name))
			}
			continue
		}

		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			flags := arg[1:]
			if len(flags) == 1 {
				opt, ok := findOption(func(o Option) bool { return o.Short == flags })
				if ok {
					providedKeys[opt.Long] = true
					if opt.HasValue {
						val := ""
						if i+1 < len(args) {
							i++
							val = args[i]
						}
						setOptionValue(parsedOptions, opt, val, seenMultiple)
					} else {
						parsedOptions[opt.Long] = true
					}
				} else if strict {
					errs = append(errs, fmt.Sprintf("Unknown option: -%s", flags))
				}
				continue
			}

			// Combined short flags, e.g. `-abc`, `-wo dist`, or `-wodist`.
			for j := 0; j < len(flags); j++ {
				shortName := string(flags[j])
				opt, ok := findOption(func(o Option) bool { return o.Short == shortName })
				if !ok {
					if strict {
						errs = append(errs, fmt.Sprintf("Unknown option: -%s", shortName))
					}
					continue
				}
				providedKeys[opt.Long] = true
				if opt.HasValue {
					remainder := flags[j+1:]
					val := remainder
					if val == "" && i+1 < len(args) {
						i++
						val = args[i]
					}
					setOptionValue(parsedOptions, opt, val, seenMultiple)
					break
				}
				parsedOptions[opt.Long] = true
			}
			continue
		}

		parsedArgs = append(parsedArgs, arg)
	}

	// Everything after `--` is strictly positional.
	parsedArgs = append(parsedArgs, passthrough...)

	for _, opt := range c.Options {
		if opt.Required && !providedKeys[opt.Long] && parsedOptions[opt.Long] == nil {
			errs = append(errs, fmt.Sprintf("Missing required option: --%s", opt.Long))
		}
	}

	return parsedArgs, parsedOptions, errs
}

// CLI is a command-line application composed of commands and global options.
type CLI struct {
	Name          string
	Version       string
	Description   string
	Commands      []*Command
	GlobalOptions []Option
	StrictOptions bool
	Stdout        io.Writer
	Stderr        io.Writer

	parsedGlobal map[string]any
}

// New creates a new CLI with built-in -v/--version and -h/--help options.
func New(name, version, description string, opts ...CLIOptions) *CLI {
	var cfg CLIOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	stdout := cfg.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := cfg.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	c := &CLI{
		Name:          name,
		Version:       version,
		Description:   description,
		StrictOptions: cfg.StrictOptions,
		Stdout:        stdout,
		Stderr:        stderr,
		parsedGlobal:  make(map[string]any),
	}
	c.AddGlobalOption(Option{Short: "v", Long: "version", Description: "Show version number"})
	c.AddGlobalOption(Option{Short: "h", Long: "help", Description: "Show help message"})
	return c
}

// AddCommand registers a sub-command and returns the CLI for chaining.
func (c *CLI) AddCommand(cmd *Command) *CLI {
	c.Commands = append(c.Commands, cmd)
	return c
}

// AddGlobalOption registers a global option and returns the CLI for chaining.
func (c *CLI) AddGlobalOption(opt Option) *CLI {
	c.GlobalOptions = append(c.GlobalOptions, opt)
	return c
}

// GetCommand returns the registered command matching name, or nil if not found.
func (c *CLI) GetCommand(name string) *Command {
	for _, cmd := range c.Commands {
		if cmd.Name == name {
			return cmd
		}
	}
	return nil
}

// GlobalOptionValues returns global option values parsed during the last Parse call.
func (c *CLI) GlobalOptionValues() Values {
	return NewValues(c.parsedGlobal)
}

// Parse parses command-line arguments (typically os.Args[1:]) and runs the
// matching command. Returns an error on invalid flags, missing required
// options, or unknown commands; it never calls os.Exit.
func (c *CLI) Parse(ctx context.Context, args []string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	globalValues, remaining, errs := c.extractLeadingGlobalOptions(args)
	c.parsedGlobal = globalValues

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}

	if len(remaining) == 0 {
		if isBoolTrue(globalValues["version"]) {
			c.ShowVersion()
			return nil
		}
		c.ShowHelp()
		return nil
	}

	commandName := remaining[0]
	commandArgs := remaining[1:]

	cmd := c.GetCommand(commandName)
	if cmd == nil {
		flagsAndArgs, _ := splitPassthrough(remaining)
		if isBoolTrue(globalValues["version"]) || slices.Contains(flagsAndArgs, "-v") || slices.Contains(flagsAndArgs, "--version") {
			c.ShowVersion()
			return nil
		}
		if isBoolTrue(globalValues["help"]) || slices.Contains(flagsAndArgs, "-h") || slices.Contains(flagsAndArgs, "--help") {
			c.ShowHelp()
			return nil
		}
		c.ShowHelp()
		return fmt.Errorf("Unknown command: %s", commandName)
	}

	strict := c.StrictOptions || cmd.StrictOptions
	return cmd.parseArgs(ctx, commandArgs, c.GlobalOptions, globalValues, strict, c.Stdout)
}

// ShowVersion writes the application name and version to Stdout.
func (c *CLI) ShowVersion() {
	fmt.Fprintf(c.Stdout, "%s v%s\n", c.Name, c.Version)
}

// ShowHelp writes usage, registered commands, and global options to Stdout.
func (c *CLI) ShowHelp() {
	fmt.Fprintf(c.Stdout, "%s: %s\n\n", c.Name, c.Description)
	fmt.Fprintln(c.Stdout, "Usage: <command> [options]")

	if len(c.Commands) > 0 {
		fmt.Fprintln(c.Stdout, "\nCommands:")
		for _, cmd := range c.Commands {
			fmt.Fprintf(c.Stdout, "  %s\t\t%s\n", cmd.Name, cmd.Description)
		}
	}

	if len(c.GlobalOptions) > 0 {
		fmt.Fprintln(c.Stdout, "\nGlobal Options:")
		for _, opt := range c.GlobalOptions {
			shortFlag := ""
			if opt.Short != "" {
				shortFlag = "-" + opt.Short + ", "
			}
			valueIndicator := ""
			if opt.HasValue {
				valueIndicator = " <value>"
			}
			defaultText := ""
			if opt.Default != nil {
				defaultText = fmt.Sprintf(" (default: %v)", opt.Default)
			}
			fmt.Fprintf(c.Stdout, "  %s--%s%s\t\t%s%s\n", shortFlag, opt.Long, valueIndicator, opt.Description, defaultText)
		}
	}
}

// ShowCommandHelp writes help for the named command to Stdout.
func (c *CLI) ShowCommandHelp(name string) error {
	cmd := c.GetCommand(name)
	if cmd == nil {
		return fmt.Errorf("Unknown command: %s", name)
	}
	cmd.ShowHelp(c.Stdout)
	return nil
}

func (c *CLI) extractLeadingGlobalOptions(args []string) (map[string]any, []string, []string) {
	flagsAndArgs, passthrough := splitPassthrough(args)
	globalValues := make(map[string]any)
	var errs []string
	seenMultiple := make(map[string]bool)

	findGlobal := func(match func(Option) bool) (Option, bool) {
		for _, opt := range c.GlobalOptions {
			if match(opt) {
				return opt, true
			}
		}
		return Option{}, false
	}

	i := 0
	for i < len(flagsAndArgs) {
		arg := flagsAndArgs[i]

		if strings.HasPrefix(arg, "--no-") && len(arg) > 5 {
			name := arg[5:]
			if opt, ok := findGlobal(func(o Option) bool { return o.Long == name && !o.HasValue }); ok {
				globalValues[opt.Long] = false
				i++
				continue
			}
			if c.StrictOptions {
				errs = append(errs, fmt.Sprintf("Unknown option: %s", arg))
				i++
				continue
			}
			break
		}

		if strings.HasPrefix(arg, "--") && len(arg) > 2 {
			name, inlineVal, hasEq := strings.Cut(arg[2:], "=")
			if opt, ok := findGlobal(func(o Option) bool { return o.Long == name }); ok {
				if opt.HasValue {
					val := ""
					if hasEq {
						val = inlineVal
					} else if i+1 < len(flagsAndArgs) {
						i++
						val = flagsAndArgs[i]
					}
					setOptionValue(globalValues, opt, val, seenMultiple)
				} else if hasEq {
					globalValues[opt.Long] = inlineVal != "false"
				} else {
					globalValues[opt.Long] = true
				}
				i++
				continue
			}
			break
		}

		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			flags := arg[1:]
			if len(flags) == 1 {
				if opt, ok := findGlobal(func(o Option) bool { return o.Short == flags }); ok {
					if opt.HasValue {
						val := ""
						if i+1 < len(flagsAndArgs) {
							i++
							val = flagsAndArgs[i]
						}
						setOptionValue(globalValues, opt, val, seenMultiple)
					} else {
						globalValues[opt.Long] = true
					}
					i++
					continue
				}
				break
			}

			allKnown := true
			for j := 0; j < len(flags); j++ {
				s := string(flags[j])
				opt, ok := findGlobal(func(o Option) bool { return o.Short == s })
				if !ok {
					allKnown = false
					break
				}
				if opt.HasValue {
					break
				}
			}
			if !allKnown {
				break
			}

			for j := 0; j < len(flags); j++ {
				s := string(flags[j])
				opt, _ := findGlobal(func(o Option) bool { return o.Short == s })
				if opt.HasValue {
					remainder := flags[j+1:]
					val := remainder
					if val == "" && i+1 < len(flagsAndArgs) {
						i++
						val = flagsAndArgs[i]
					}
					setOptionValue(globalValues, opt, val, seenMultiple)
					break
				}
				globalValues[opt.Long] = true
			}
			i++
			continue
		}

		break
	}

	remaining := slices.Clone(flagsAndArgs[i:])
	if len(passthrough) > 0 {
		remaining = append(remaining, "--")
		remaining = append(remaining, passthrough...)
	}
	return globalValues, remaining, errs
}

func splitPassthrough(args []string) (flagsAndArgs []string, passthrough []string) {
	idx := slices.Index(args, "--")
	if idx == -1 {
		return args, nil
	}
	return args[:idx], args[idx+1:]
}

func setOptionValue(target map[string]any, opt Option, value string, seenMultiple map[string]bool) {
	if opt.Multiple {
		if !seenMultiple[opt.Long] {
			target[opt.Long] = []string{}
			seenMultiple[opt.Long] = true
		}
		existing, _ := target[opt.Long].([]string)
		target[opt.Long] = append(existing, value)
		return
	}
	target[opt.Long] = value
}

func isBoolTrue(v any) bool {
	b, ok := v.(bool)
	return ok && b
}
