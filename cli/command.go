package cli

import (
	"flag"
	"slices"
	"strings"
)

type FnFlags func(flags *flag.FlagSet)

// FnExecute runs a command with its arguments that are not flags, and returns the exit code.
type FnExecute func(args []string) int

// SCommand is one command of the program, like test or server.
type SCommand struct {
	Name string
	// Order places the command in the help, lower first
	Order int
	// Arguments are shown after the name in the usage, like "[file...]"
	Arguments   string
	Summary     string
	Description []string

	// MinArgs and MaxArgs bound the arguments that are not flags, a MaxArgs below 0 allows any number
	MinArgs int
	MaxArgs int

	Flags   FnFlags
	Execute FnExecute
}

type TList []*SCommand

// List holds every command, the command packages add themselves to it in their init.
var List TList

func Register(command *SCommand) {
	List = append(List, command)
	slices.SortStableFunc(List, func(a *SCommand, b *SCommand) int { return a.Order - b.Order })
}

func (this TList) Find(name string) *SCommand {
	for _, command := range this {
		if command.Name == name {
			return command
		}
	}

	return nil
}

func (this SCommand) Usage() string {
	var builder strings.Builder
	builder.WriteString(Program)
	builder.WriteRune(' ')
	builder.WriteString(this.Name)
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
func (this SCommand) flagSet() *flag.FlagSet {
	var flags = flag.NewFlagSet(this.Name, flag.ContinueOnError)
	// NOTE: The errors and the help are printed by Run, so the flag package stays silent
	flags.SetOutput(discard{})
	flags.Usage = func() {}
	if this.Flags != nil {
		this.Flags(flags)
	}

	return flags
}

type discard struct{}

func (discard) Write(data []byte) (int, error) { return len(data), nil }
