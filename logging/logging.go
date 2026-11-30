// Package logging sets up clogger for the program: plain messages for what the user reads, debug messages only
// with --verbose, and colors only when the output is a terminal.
package logging

import (
	"log"
	"os"

	"codeberg.org/CTNOriginals/clogger"
)

// Verbose turns on the debug messages.
var Verbose = false

var base = clogger.Default.Clone(clogger.SClog{
	PrefixMask: clogger.PrefixName,
	Config: &clogger.SConfig{
		Color:              colored,
		ColorizeStackTrace: colored,
		FormatStackTrace:   true,
	},
	LogLevelState: clogger.MLogLevelState{
		clogger.LogDebug: func() bool { return Verbose },
	},
	LogLevelPrefix: clogger.MLogLevelPrefix{
		clogger.LogError | clogger.LogFatal: clogger.PrefixLevel,
	},
})

var errors = New("factorio-headless")

func init() {
	// NOTE: clogger writes through the standard logger, which goes to stderr by default
	log.SetOutput(os.Stdout)
}

// New returns the logger of a package.
func New(name string) clogger.SClog {
	return base.Clone(clogger.SClog{Name: name})
}

// Fatalf prints the error and exits with code 1. Unlike clogger's Fatal it prints no stack trace, since the error is
// meant for the user and not a bug.
func Fatalf(format string, args ...any) {
	errors.Errorf(format, args...)
	os.Exit(1)
}

// Check exits with the error when there is one.
func Check(err error) {
	if err != nil {
		Fatalf("%s", err.Error())
	}
}
