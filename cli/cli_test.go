package cli

import (
	"flag"
	"slices"
	"strings"
	"testing"
)

func TestParseMixesFlagsAndArguments(t *testing.T) {
	var ticks int
	var verbose bool
	var command = &Definition{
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
	var command = &Definition{Name: "upgrade", MinArgs: 2, MaxArgs: 2}

	if _, err := parse(command, []string{"one"}); err == nil {
		t.Error("too few arguments were accepted")
	}
	if _, err := parse(command, []string{"one", "two", "three"}); err == nil {
		t.Error("too many arguments were accepted")
	}
}

func TestRunFindsSubcommandsAndHelp(t *testing.T) {
	var ran []string
	var record = func(name string) FnExecute {
		return func(args []string) int {
			ran = append(ran, name+" "+strings.Join(args, ","))
			return ExitOk
		}
	}

	var stop = &Definition{Name: "stop", Execute: record("stop")}
	var server = &Definition{Name: "server", MaxArgs: 0, Options: TList{stop}, Execute: record("server")}
	var test = &Definition{Name: "test", MaxArgs: -1, Execute: record("test")}

	var cases = []struct {
		args     []string
		code     int
		expected string
	}{
		{[]string{"server"}, ExitOk, "server "},
		{[]string{"server", "stop"}, ExitOk, "stop "},
		{[]string{"test", "floor", "help"}, ExitOk, "test floor,help"},
		{[]string{"test", "help"}, ExitOk, ""},
		{[]string{"server", "stop", "--help"}, ExitOk, ""},
		{[]string{"nothing"}, ExitUsage, ""},
	}

	for _, entry := range cases {
		ran = nil
		var code = Run(entry.args, server, test)
		var got = strings.Join(ran, ";")
		if code != entry.code || got != entry.expected {
			t.Errorf("Run(%v) = %d and ran %q, want %d and %q", entry.args, code, got, entry.code, entry.expected)
		}
	}
}
