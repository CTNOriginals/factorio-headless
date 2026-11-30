package clog

import "os"

// colored is false when the output is not a terminal or NO_COLOR is set, see https://no-color.org
var colored = isTerminal(os.Stdout) && isTerminal(os.Stderr) && os.Getenv("NO_COLOR") == ""

func isTerminal(file *os.File) bool {
	var info, err = file.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice != 0
}

func paint(code string, text string) string {
	if !colored {
		return text
	}

	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func Red(text string) string    { return paint("31", text) }
func Green(text string) string  { return paint("32", text) }
func Yellow(text string) string { return paint("33", text) }
func Bold(text string) string   { return paint("1", text) }
func Dim(text string) string    { return paint("2", text) }
