package cli

import (
	"flag"
	"fmt"
	"strings"
)

// FnFlags adds the flags of a command to its flag set.
type FnFlags func(flags *flag.FlagSet)

// FnExecute runs a command with its arguments that are not flags, and returns the exit code.
type FnExecute func(args []string) int

// Definition is a command of the program, like test or server. A command can have subcommands in Options.
type Definition struct {
	Name string
	// Description is shown in the help: the first line next to the name, the rest below it
	Description []string
	// Arguments are shown after the name in the usage, like "[test...]"
	Arguments string
	// Options are the subcommands, which are named after this command, like "server stop"
	Options TList

	// MinArgs and MaxArgs bound the arguments that are not flags, a MaxArgs below 0 allows any number
	MinArgs int
	MaxArgs int

	Flags FnFlags
	// Execute runs the command. A command without one only groups its Options
	Execute FnExecute

	// Hidden keeps the command out of the help
	Hidden bool
}

// summary returns the first line of the description.
func (this Definition) summary() string {
	if len(this.Description) == 0 {
		return ""
	}

	return this.Description[0]
}

// usage returns how the command is called, with the names of the commands it is under in path.
func (this Definition) usage(path []string) string {
	var builder strings.Builder
	builder.WriteString(Program)
	for _, name := range path {
		builder.WriteRune(' ')
		builder.WriteString(name)
	}

	if len(this.Options) > 0 && this.Execute == nil {
		builder.WriteString(" <command>")
	} else if len(this.Options) > 0 {
		builder.WriteString(" [command]")
	}
	if this.Flags != nil {
		builder.WriteString(" [flags]")
	}
	if this.Arguments != "" {
		builder.WriteRune(' ')
		builder.WriteString(this.Arguments)
	}

	return builder.String()
}

// flagSet returns the flags of the command, which are parsed by the caller.
func (this Definition) flagSet() *flag.FlagSet {
	var flags = flag.NewFlagSet(this.Name, flag.ContinueOnError)
	// NOTE: The errors and the help are printed by Run, so the flag package stays silent
	flags.SetOutput(discard{})
	flags.Usage = func() {}
	if this.Flags != nil {
		this.Flags(flags)
	}

	return flags
}

// node returns the command as a tree for the help. With recurse it has its whole description and its subcommands.
func (this Definition) node(recurse bool) STreeNode {
	var node = STreeNode{Title: this.Name}
	if summary := this.summary(); summary != "" {
		node.Title += ": " + summary
	}
	if recurse && len(this.Description) > 1 {
		node.Body = this.Description[1:]
	}
	if recurse {
		node.Children = this.Options.nodes(recurse)
	}

	return node
}

// Help shows the usage, description, subcommands and flags of the command.
func (this Definition) Help(path []string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "usage: %s\n\n", this.usage(path))
	builder.WriteString(FormatTree(this.node(true)))

	var flags = this.flagSet()
	var lines [][2]string
	var width = 0
	flags.VisitAll(func(entry *flag.Flag) {
		var valueName, description = flag.UnquoteUsage(entry)
		var name = "--" + entry.Name
		if valueName != "" {
			name += " " + valueName
		}
		if entry.DefValue != "" && entry.DefValue != "false" && entry.DefValue != "0" {
			description += " (default " + entry.DefValue + ")"
		}
		width = max(width, len(name))
		lines = append(lines, [2]string{name, description})
	})

	if len(lines) > 0 {
		builder.WriteString("\nflags:\n")
		for _, line := range lines {
			fmt.Fprintf(&builder, "  %-*s  %s\n", width, line[0], line[1])
		}
	}

	return builder.String()
}

type discard struct{}

func (discard) Write(data []byte) (int, error) { return len(data), nil }
