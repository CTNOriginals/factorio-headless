package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// Interactive is true while commands run in the shell, for commands that work differently there.
var Interactive = false

var shellExitHooks []func()

// OnShellExit runs hook when the shell ends, to stop what a command left running in it.
func OnShellExit(hook func()) {
	shellExitHooks = append(shellExitHooks, hook)
}

func shellDefinition(root *Definition) *Definition {
	return &Definition{
		Name: "shell",
		Description: []string{
			"Type commands at a prompt, one after another, like: test floor",
			"",
			"Everything works as on the command line, help included. A failing command does not end the shell.",
			"exit or Ctrl+D leaves it, and stops what it started.",
		},
		MaxArgs: 0,
		Execute: func(args []string) int {
			return runShell(root, os.Stdin)
		},
	}
}

// runShell reads lines from input and runs each as a command until exit or the end of the input.
func runShell(root *Definition, input io.Reader) int {
	if Interactive {
		clog.Error("already in the shell")
		return ExitUsage
	}

	Interactive = true
	defer func() {
		for _, hook := range shellExitHooks {
			hook()
		}
		shellExitHooks = nil
		Interactive = false
	}()

	fmt.Printf("%s shell %s, type help for the commands and exit to leave\n", Program, Version)

	var scanner = bufio.NewScanner(input)
	for {
		fmt.Print("» ")
		if !scanner.Scan() {
			fmt.Println()
			break
		}

		var words, err = SplitLine(scanner.Text())
		if err != nil {
			clog.Error(err.Error())
			continue
		}
		if len(words) == 0 {
			continue
		}
		if words[0] == "exit" || words[0] == "quit" {
			break
		}

		dispatch(root, words)
	}

	return ExitOk
}

// SplitLine splits a typed line into words at spaces. Text in double or single quotes stays one word, without the
// quotes, so the other kind of quote can be used inside it.
func SplitLine(line string) ([]string, error) {
	var words []string
	var word strings.Builder
	var inWord = false
	var quote rune = 0

	for _, char := range line {
		switch {
		case quote != 0 && char == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(char)
		case char == '"' || char == '\'':
			quote = char
			inWord = true
		case unicode.IsSpace(char):
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(char)
			inWord = true
		}
	}

	if quote != 0 {
		return nil, errors.New("a quote is not closed")
	}
	if inWord {
		words = append(words, word.String())
	}

	return words, nil
}
