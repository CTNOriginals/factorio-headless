// Package cli runs the commands of the program, prints their help and parses their flags.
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

// Version is filled in by main from the build.
var Version = "dev"

const (
	ExitOk    = 0
	ExitFail  = 1
	ExitUsage = 2
)

// Run runs the command named by the first argument and returns the exit code.
func Run(arguments []string) int {
	if len(arguments) == 0 {
		fmt.Fprint(os.Stderr, Help())
		return ExitUsage
	}

	var name = arguments[0]
	switch name {
	case "help", "-h", "--help":
		return runHelp(arguments[1:])
	case "version", "--version":
		fmt.Println(Program + " " + Version)
		return ExitOk
	}

	var command = List.Find(name)
	if command == nil {
		clog.Errorf("unknown command %q, run %s help to see the commands", name, Program)
		return ExitUsage
	}

	var args, err = parse(command, arguments[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Print(command.Help())
		return ExitOk
	}
	if err != nil {
		clog.Error(err.Error())
		fmt.Fprintf(os.Stderr, "usage: %s\n", command.Usage())
		return ExitUsage
	}

	return command.Execute(args)
}

// parse reads the flags of the command and returns the other arguments, which may be mixed with the flags.
// Everything after "--" is an argument.
func parse(command *SCommand, arguments []string) ([]string, error) {
	var flags = command.flagSet()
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

	if len(args) < command.MinArgs || (command.MaxArgs >= 0 && len(args) > command.MaxArgs) {
		return nil, fmt.Errorf("%s takes %s", command.Name, argumentCount(command.MinArgs, command.MaxArgs))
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

func runHelp(arguments []string) int {
	if len(arguments) == 0 {
		fmt.Print(Help())
		return ExitOk
	}

	var command = List.Find(arguments[0])
	if command == nil {
		clog.Errorf("unknown command %q", arguments[0])
		return ExitUsage
	}

	fmt.Print(command.Help())
	return ExitOk
}

// Help lists every command with its summary.
func Help() string {
	var width = len("version")
	for _, command := range List {
		width = max(width, len(command.Name))
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "%s runs Factorio mods headless: automated tests, and a local server to talk to over RCON.\n\n", Program)
	fmt.Fprintf(&builder, "usage: %s <command> [flags] [arguments]\n\ncommands:\n", Program)
	for _, command := range List {
		fmt.Fprintf(&builder, "  %-*s  %s\n", width, command.Name, command.Summary)
	}
	fmt.Fprintf(&builder, "  %-*s  %s\n", width, "help", "Show the help of a command")
	fmt.Fprintf(&builder, "  %-*s  %s\n", width, "version", "Print the version")
	fmt.Fprintf(&builder, "\nRun %s help <command> for its flags.\n", Program)

	return builder.String()
}

// Help shows the usage, description and flags of the command.
func (this SCommand) Help() string {
	var builder strings.Builder
	builder.WriteString("usage: ")
	builder.WriteString(this.Usage())
	builder.WriteString("\n\n")
	builder.WriteString(this.Summary)
	builder.WriteRune('\n')

	if len(this.Description) > 0 {
		builder.WriteRune('\n')
		for _, line := range this.Description {
			builder.WriteString(line)
			builder.WriteRune('\n')
		}
	}

	var flags = this.flagSet()
	var lines [][2]string
	var width = 0
	flags.VisitAll(func(entry *flag.Flag) {
		var valueName, usage = flag.UnquoteUsage(entry)
		var name = "--" + entry.Name
		if valueName != "" {
			name += " " + valueName
		}
		if entry.DefValue != "" && entry.DefValue != "false" && entry.DefValue != "0" {
			usage += " (default " + entry.DefValue + ")"
		}
		width = max(width, len(name))
		lines = append(lines, [2]string{name, usage})
	})

	if len(lines) > 0 {
		builder.WriteString("\nflags:\n")
		for _, line := range lines {
			fmt.Fprintf(&builder, "  %-*s  %s\n", width, line[0], line[1])
		}
	}

	return builder.String()
}
