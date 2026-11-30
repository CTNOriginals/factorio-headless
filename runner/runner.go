// Package runner starts Factorio on a scenario for a test or a smoke run, and reads the result from its output.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"factorio-headless/harness"
	"factorio-headless/logging"
	"factorio-headless/settings"
)

var clog = logging.New("runner")

// SRunner runs Factorio headless on a scenario, with the mods folder that is already built.
type SRunner struct {
	Settings settings.SSettings
	Scenario string
	// Ticks is how long a run lasts, a test that has not finished by then fails
	Ticks int
	// Timeout stops a run that takes longer than this in real time
	Timeout time.Duration
}

// SResult is how a run went.
type SResult struct {
	Name     string
	Passed   bool
	Message  string
	ExitCode int
	Duration time.Duration
	// Output is everything Factorio printed, which is also kept in OutputFile
	Output     string
	OutputFile string
}

// Test runs one test file.
func (this SRunner) Test(test harness.STest) SResult {
	var err = harness.Write(this.Settings.Workspace.Mods(), this.Settings.Factorio, this.Settings.Project.Name(), test)
	if err != nil {
		return SResult{Name: test.Name, Message: err.Error(), ExitCode: -1}
	}

	var result = this.launch(test.Name)

	// NOTE: Factorio exits cleanly when the ticks run out, so a test passes only when the harness says so
	var passed, message = readMarkers(result.Output, test.Name)
	switch {
	case message != "":
		result.Passed = false
		result.Message = message
	case !result.Passed:
		// Factorio failed or timed out before the test ended, its message stays
	case passed:
		result.Passed = true
	default:
		result.Passed = false
		result.Message = fmt.Sprintf("did not finish within %d ticks", this.Ticks)
	}

	return result
}

// Smoke loads the scenario and runs it for the ticks, which passes when Factorio does not fail.
func (this SRunner) Smoke() SResult {
	return this.launch("smoke")
}

// launch starts Factorio and waits for it. The result passes when Factorio exited cleanly in time.
func (this SRunner) launch(name string) SResult {
	var result = SResult{Name: name}
	var workspace = this.Settings.Workspace

	var args = workspace.FactorioArgs(
		"--test-scenario", this.Scenario,
		"--test-ticks", strconv.Itoa(this.Ticks),
		"--disable-audio",
	)

	var ctx, cancel = context.WithTimeout(context.Background(), this.Timeout)
	defer cancel()

	var output bytes.Buffer
	var command = this.Settings.Factorio.Command(ctx, args...)
	command.Stdout = &output
	if logging.Verbose {
		command.Stdout = io.MultiWriter(&output, os.Stdout)
	}
	command.Stderr = command.Stdout
	clog.Debugf("%s %s", command.Path, strings.Join(args, " "))

	var start = time.Now()
	var err = command.Run()
	result.Duration = time.Since(start)
	result.Output = output.String()

	result.OutputFile = filepath.Join(workspace.Logs(), strings.ReplaceAll(name, "/", "_")+".log")
	if mkdirErr := os.MkdirAll(workspace.Logs(), 0o755); mkdirErr == nil {
		var _ = os.WriteFile(result.OutputFile, output.Bytes(), 0o644)
	}

	if ctx.Err() != nil {
		result.Message = fmt.Sprintf("Factorio did not exit within %s", this.Timeout)
		result.ExitCode = -1
		return result
	}

	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		result.ExitCode = exitError.ExitCode()
		result.Message = fmt.Sprintf("Factorio exited with code %d", result.ExitCode)
		return result
	}
	if err != nil {
		result.Message = fmt.Sprintf("cannot start Factorio: %v", err)
		result.ExitCode = -1
		return result
	}

	result.Passed = true
	return result
}

// readMarkers returns whether the harness logged a pass for the test, or the message of its failure.
func readMarkers(output string, name string) (bool, string) {
	for line := range strings.Lines(output) {
		if strings.Contains(line, harness.PassMarker+name) {
			return true, ""
		}

		var _, failure, found = strings.Cut(line, harness.FailMarker+name+": ")
		if found {
			return false, strings.TrimSpace(failure)
		}
	}

	return false, ""
}

// Problems returns the lines of the output that report an error or a warning.
func (this SResult) Problems() []string {
	var lines []string
	for line := range strings.Lines(this.Output) {
		if hasWord(line, "Error") || hasWord(line, "Warning") {
			lines = append(lines, strings.TrimRight(line, "\r\n"))
		}
	}

	return lines
}

func hasWord(line string, word string) bool {
	var words = strings.FieldsFunc(line, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})

	return slices.Contains(words, word)
}
