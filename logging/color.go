package logging

import (
	"os"

	"codeberg.org/CTNOriginals/colorizer"
)

// colored is false when the output is not a terminal or NO_COLOR is set, see https://no-color.org
var colored = isTerminal(os.Stdout) && isTerminal(os.Stderr) && os.Getenv("NO_COLOR") == ""

func isTerminal(file *os.File) bool {
	var info, err = file.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice != 0
}

// paint applies a colorizer function when the output is colored.
func paint(apply func(string) string, text string) string {
	if !colored {
		return text
	}

	return apply(text)
}

func Red(text string) string   { return paint(colorizer.Red, text) }
func Green(text string) string { return paint(colorizer.Green, text) }
func Dim(text string) string   { return paint(colorizer.Dim, text) }
