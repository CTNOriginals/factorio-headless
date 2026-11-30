// Package clog prints the output of factorio-headless: plain messages to stdout, warnings and errors to stderr.
package clog

import (
	"fmt"
	"os"
)

// Verbose turns on the debug messages.
var Verbose = false

// SClog prints the messages of one package. Its name is only shown on debug messages.
type SClog struct {
	Name string
}

func New(name string) SClog {
	return SClog{Name: name}
}

func (this SClog) Info(message string) {
	fmt.Fprintln(os.Stdout, message)
}

func (this SClog) Infof(format string, args ...any) {
	this.Info(fmt.Sprintf(format, args...))
}

func (this SClog) Debug(message string) {
	if Verbose {
		fmt.Fprintln(os.Stdout, Dim("["+this.Name+"] "+message))
	}
}

func (this SClog) Debugf(format string, args ...any) {
	this.Debug(fmt.Sprintf(format, args...))
}

func (this SClog) Warn(message string) {
	fmt.Fprintln(os.Stderr, Yellow("warning: ")+message)
}

func (this SClog) Warnf(format string, args ...any) {
	this.Warn(fmt.Sprintf(format, args...))
}

func (this SClog) Error(message string) {
	fmt.Fprintln(os.Stderr, Red("error: ")+message)
}

func (this SClog) Errorf(format string, args ...any) {
	this.Error(fmt.Sprintf(format, args...))
}

// Fatal prints the error and exits with code 1.
func (this SClog) Fatal(message string) {
	this.Error(message)
	os.Exit(1)
}

func (this SClog) Fatalf(format string, args ...any) {
	this.Fatal(fmt.Sprintf(format, args...))
}

// Check exits with the error when there is one.
func (this SClog) Check(err error) {
	if err != nil {
		this.Fatal(err.Error())
	}
}
