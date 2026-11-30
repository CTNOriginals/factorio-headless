// Package logging sets up clogger for the program. Logs go to stderr, so stdout only holds results. Debug messages only
// with --verbose, and colors only when the output is a terminal.
package logging

import "codeberg.org/CTNOriginals/clogger"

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

// New returns the logger of a package.
func New(name string) clogger.SClog {
	return base.Clone(clogger.SClog{Name: name})
}

// SExit stops the command that is running with an exit code. cli.Run recovers it, so in the shell only the command
// ends and not the program.
type SExit struct {
	Code int
}

// Fatalf prints the error and stops the command with code 1. Unlike clogger's Fatal it prints no stack trace, since
// the error is meant for the user and not a bug.
func Fatalf(format string, args ...any) {
	errors.Errorf(format, args...)
	panic(SExit{Code: 1})
}

// Check stops the command with the error when there is one.
func Check(err error) {
	if err != nil {
		Fatalf("%s", err.Error())
	}
}
