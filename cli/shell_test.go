package cli

import (
	"slices"
	"strings"
	"testing"

	"factorio-headless/logging"
)

func TestSplitLine(t *testing.T) {
	var cases = map[string][]string{
		"test floor --without space-age":       {"test", "floor", "--without", "space-age"},
		`server rcon "game.print('hi there')"`: {"server", "rcon", "game.print('hi there')"},
		"  spaced   out \r":                    {"spaced", "out"},
		`a "" b`:                               {"a", "", "b"},
		`--data 'C:/my folder'/work`:           {"--data", "C:/my folder/work"},
		"":                                     nil,
	}
	for line, expected := range cases {
		var words, err = SplitLine(line)
		if err != nil || !slices.Equal(words, expected) {
			t.Errorf("SplitLine(%q) = %q, %v, want %q", line, words, err, expected)
		}
	}

	if _, err := SplitLine(`rcon "not closed`); err == nil {
		t.Error("an open quote was accepted")
	}
}

func TestShellKeepsRunningAfterAFailure(t *testing.T) {
	var ran []string
	var fail = &Definition{Name: "fail", Execute: func(args []string) int {
		ran = append(ran, "fail")
		logging.Fatalf("this command fails")
		return ExitOk
	}}
	var echo = &Definition{Name: "echo", MaxArgs: -1, Execute: func(args []string) int {
		ran = append(ran, "echo "+strings.Join(args, ","))
		return ExitOk
	}}

	var stopped = false
	var root = &Definition{Name: Program, Options: TList{fail, echo}}
	OnShellExit(func() { stopped = true })

	runShell(root, strings.NewReader("fail\necho \"a b\" c\nexit\necho never\n"))

	if !slices.Equal(ran, []string{"fail", "echo a b,c"}) {
		t.Errorf("ran %q", ran)
	}
	if !stopped || Interactive {
		t.Errorf("the exit hook ran: %v, still interactive: %v", stopped, Interactive)
	}
}
