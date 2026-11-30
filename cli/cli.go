// Package cli runs the commands of the program, prints their help and parses their flags.
//
// The words before the flags and arguments name a command and its subcommands. "help" after those words prints the
// help of that command, and --help or -h works anywhere.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"factorio-headless/logging"
)

var clog = logging.New("cli")

// Program is the name the program is called by in the help.
const Program = "factorio-headless"

// About is shown at the top of the help.
var About = ""

// Version is filled in by main from the build.
var Version = "dev"

const (
	ExitOk    = 0
	ExitFail  = 1
	ExitUsage = 2
)

// Run runs the command that the arguments name, from the commands in the order of the help, and returns the exit code.
func Run(arguments []string, commands ...*Definition) int {
	var root = &Definition{Name: Program, Description: []string{About}, Options: commands}
	root.Options = append(root.Options, shellDefinition(root), helpDefinition(root), versionDefinition())

	return dispatch(root, arguments)
}

// dispatch runs the command of root that the arguments name.
func dispatch(root *Definition, arguments []string) int {
	// The words that name commands are taken off the front until one is not a subcommand
	var definition = root
	var path []string
	for len(arguments) > 0 {
		var next = definition.Options.GetDefinitionByName(arguments[0])
		if next == nil {
			break
		}
		definition = next
		path = append(path, arguments[0])
		arguments = arguments[1:]
	}

	if definition == root && len(arguments) > 0 && arguments[0] == "--version" {
		arguments[0] = "version"
		return dispatch(root, arguments)
	}
	if definition == root {
		if len(arguments) > 0 && !isHelpFlag(arguments[0]) {
			clog.Errorf("unknown command %q, run %s help to see the commands", arguments[0], Program)
			return ExitUsage
		}
		fmt.Print(rootHelp(root))
		if len(arguments) == 0 {
			return ExitUsage
		}
		return ExitOk
	}

	// NOTE: "help" only counts right after the command words, so it can still be the value of an argument
	if len(arguments) > 0 && arguments[0] == "help" && definition.Name != "help" {
		fmt.Print(definition.Help(path))
		return ExitOk
	}

	if definition.Execute == nil {
		fmt.Fprint(os.Stderr, definition.Help(path))
		return ExitUsage
	}

	var args, err = parse(definition, arguments)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Print(definition.Help(path))
		return ExitOk
	}
	if err != nil {
		clog.Error(err.Error())
		fmt.Fprintf(os.Stderr, "usage: %s\n", definition.usage(path))
		return ExitUsage
	}

	return execute(definition, args)
}

// execute runs the command and returns its exit code, also when it stopped early through logging.Check.
func execute(definition *Definition, args []string) (code int) {
	defer func() {
		var recovered = recover()
		if recovered == nil {
			return
		}
		if exit, ok := recovered.(logging.SExit); ok {
			code = exit.Code
			return
		}
		panic(recovered)
	}()

	return definition.Execute(args)
}

func isHelpFlag(argument string) bool {
	return argument == "--help" || argument == "-h" || argument == "-help"
}

// parse reads the flags of the command and returns the other arguments, which may be mixed with the flags.
// Everything after "--" is an argument.
func parse(definition *Definition, arguments []string) ([]string, error) {
	var flags = definition.flagSet()
	var args []string

	var afterFlags []string
	if index := slices.Index(arguments, "--"); index >= 0 {
		afterFlags = arguments[index+1:]
		arguments = arguments[:index]
	}

	for len(arguments) > 0 {
		// NOTE: The flag package stops at the first argument that is not a flag, so that one is taken and the rest parsed again
		var err = flags.Parse(arguments)
		if err != nil {
			return nil, err
		}

		arguments = flags.Args()
		if len(arguments) > 0 {
			args = append(args, arguments[0])
			arguments = arguments[1:]
		}
	}
	args = append(args, afterFlags...)

	if len(args) < definition.MinArgs || (definition.MaxArgs >= 0 && len(args) > definition.MaxArgs) {
		return nil, fmt.Errorf("%s takes %s", definition.Name, argumentCount(definition.MinArgs, definition.MaxArgs))
	}

	return args, nil
}

func argumentCount(min int, max int) string {
	switch {
	case max == 0:
		return "no arguments"
	case min == max:
		return fmt.Sprintf("%d argument(s)", min)
	case max < 0:
		return fmt.Sprintf("at least %d argument(s)", min)
	}

	return fmt.Sprintf("%d to %d arguments", min, max)
}

// rootHelp lists the commands with the first line of their description.
func rootHelp(root *Definition) string {
	var builder strings.Builder
	if About != "" {
		builder.WriteString(About)
		builder.WriteString("\n\n")
	}
	fmt.Fprintf(&builder, "usage: %s <command> [flags] [arguments]\n\n", Program)
	builder.WriteString(FormatTree(STreeNode{Title: "commands", Children: root.Options.nodes(false)}))
	fmt.Fprintf(&builder, "\nPut help after a command for its description and flags, like: %s test help\n", Program)

	return builder.String()
}

// helpDefinition is the help command, which prints the help of the commands named after it.
func helpDefinition(root *Definition) *Definition {
	return &Definition{
		Name:        "help",
		Description: []string{"Show the help of a command, like: " + Program + " help test"},
		Arguments:   "[command...]",
		MaxArgs:     -1,
		Execute: func(args []string) int {
			var definition = root
			for _, name := range args {
				definition = definition.Options.GetDefinitionByName(name)
				if definition == nil {
					clog.Errorf("unknown command %q", strings.Join(args, " "))
					return ExitUsage
				}
			}

			if definition == root {
				fmt.Print(rootHelp(root))
			} else {
				fmt.Print(definition.Help(args))
			}
			return ExitOk
		},
	}
}

func versionDefinition() *Definition {
	return &Definition{
		Name:        "version",
		Description: []string{"Print the version"},
		MaxArgs:     0,
		Execute: func(args []string) int {
			fmt.Println(Program + " " + Version)
			return ExitOk
		},
	}
}
