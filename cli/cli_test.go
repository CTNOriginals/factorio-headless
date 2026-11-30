package cli

import (
	"flag"
	"slices"
	"testing"
)

func TestParseMixesFlagsAndArguments(t *testing.T) {
	var ticks int
	var verbose bool
	var command = &SCommand{
		Name:    "test",
		MaxArgs: -1,
		Flags: func(flags *flag.FlagSet) {
			flags.IntVar(&ticks, "ticks", 0, "")
			flags.BoolVar(&verbose, "verbose", false, "")
		},
	}

	var args, err = parse(command, []string{"floor", "--ticks", "60", "inputs", "--verbose", "--", "--not-a-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(args, []string{"floor", "inputs", "--not-a-flag"}) || ticks != 60 || !verbose {
		t.Errorf("got args %v, ticks %d, verbose %v", args, ticks, verbose)
	}
}

func TestParseChecksArgumentCount(t *testing.T) {
	var command = &SCommand{Name: "upgrade", MinArgs: 2, MaxArgs: 2}

	if _, err := parse(command, []string{"one"}); err == nil {
		t.Error("too few arguments were accepted")
	}
	if _, err := parse(command, []string{"one", "two", "three"}); err == nil {
		t.Error("too many arguments were accepted")
	}
}
