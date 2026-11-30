package cmdtest

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"factorio-headless/cli"
	"factorio-headless/harness"
	"factorio-headless/logging"
	"factorio-headless/project"
	"factorio-headless/runner"
	"factorio-headless/settings"
)

var clog = logging.New("test")

// SOptions are the flags of the commands that run a scenario.
type SOptions struct {
	Scenario string
	Ticks    int
	Timeout  int
}

var options SOptions

// RunFlags adds the flags of a run on a scenario, which smoke shares.
func RunFlags(flags *flag.FlagSet, ticksUsage string) {
	settings.Flags(flags)
	runner.ModFlags(flags)
	flags.StringVar(&options.Scenario, "scenario", "",
		"the `scenario` to load, as mod/name (default: from "+project.ConfigFile+", else the mod's own, else base/freeplay)")
	flags.IntVar(&options.Ticks, "ticks", 0, ticksUsage+" (default: from "+project.ConfigFile+", else 600)")
	flags.IntVar(&options.Timeout, "timeout", 0, "`seconds` before a run is stopped (default: from "+project.ConfigFile+", else 300)")
}

// NewRunner loads the settings and returns the runner for them, with the flags over the project config.
func NewRunner(loaded settings.SSettings) runner.SRunner {
	var config = loaded.Project.Config
	var scenario, err = loaded.Project.Scenario(options.Scenario)
	logging.Check(err)

	var ticks = firstSet(options.Ticks, config.Ticks, 600)
	var timeout = firstSet(options.Timeout, config.Timeout, 300)

	return runner.SRunner{
		Settings: loaded,
		Scenario: scenario,
		Ticks:    ticks,
		Timeout:  time.Duration(timeout) * time.Second,
	}
}

func firstSet(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}

	return 0
}

var def = cli.SCommand{
	Name:      "test",
	Order:     1,
	Arguments: "[test...]",
	Summary:   "Run test files of the mod, each in a new game of its scenario",
	Description: []string{
		"A test is a .lua file, a folder of them, or the name of a file in the tests folder of " + project.ConfigFile + ".",
		"Without tests, all of the tests folder is run. Files that start with _ are not tests, they can hold shared code.",
		"",
		"A test file returns a function, which runs once the scenario has set up and fails by raising an error.",
		"A test that needs time returns another function from it, which runs every tick until it returns true.",
		"Tests can require the other files of their tests folder, like require(\"tests._helpers\").",
	},
	MinArgs: 0,
	MaxArgs: -1,
	Flags: func(flags *flag.FlagSet) {
		RunFlags(flags, "the `ticks` a test has to finish in")
	},
	Execute: execute,
}

func init() {
	cli.Register(&def)
}

func execute(args []string) int {
	var loaded, err = settings.Load()
	logging.Check(err)

	var tests, findErr = findTests(loaded.Project, args)
	logging.Check(findErr)

	var run = NewRunner(loaded)
	logging.Check(runner.Prepare(loaded, harness.ModName))

	clog.Messagef("Running %d test(s) on %s with Factorio %s", len(tests), run.Scenario, loaded.Factorio.Version)

	var failed []string
	for _, test := range tests {
		var result = run.Test(test)
		report(result)
		if !result.Passed {
			failed = append(failed, test.Name)
		}
	}

	clog.Message("")
	if len(failed) > 0 {
		clog.Messagef("%s: %d of %d failed (%s)", logging.Red("FAILED"), len(failed), len(tests), strings.Join(failed, ", "))
		return cli.ExitFail
	}

	clog.Messagef("%s: all %d passed", logging.Green("PASSED"), len(tests))
	return cli.ExitOk
}

func report(result runner.SResult) {
	var duration = result.Duration.Round(100 * time.Millisecond)
	if result.Passed {
		clog.Messagef("%s %s %s", logging.Green("PASS"), result.Name, logging.Dim(duration.String()))
		return
	}

	clog.Messagef("%s %s %s", logging.Red("FAIL"), result.Name, logging.Dim(duration.String()))
	clog.Messagef("     %s", result.Message)
	if !logging.Verbose {
		for _, line := range result.Problems() {
			clog.Messagef("     %s", logging.Dim(strings.TrimSpace(line)))
		}
	}
	if result.OutputFile != "" {
		clog.Messagef("     output: %s", result.OutputFile)
	}
}

// findTests returns the tests that the arguments name, or all tests of the tests folder without arguments.
func findTests(mod project.SProject, args []string) ([]harness.STest, error) {
	var testsDir = mod.Path(mod.Config.Tests)

	if len(args) == 0 {
		if testsDir == "" {
			return nil, fmt.Errorf("no tests given, name test files or set \"tests\" to the tests folder in %s", project.ConfigFile)
		}
		args = []string{testsDir}
	}

	var tests []harness.STest
	for _, arg := range args {
		var found, err = findTest(testsDir, arg)
		if err != nil {
			return nil, err
		}
		for _, test := range found {
			var duplicate = slices.ContainsFunc(tests, func(other harness.STest) bool { return other.File == test.File })
			if !duplicate {
				tests = append(tests, test)
			}
		}
	}

	if len(tests) == 0 {
		return nil, fmt.Errorf("no test files in %s", strings.Join(args, ", "))
	}

	return tests, nil
}

// findTest returns the tests of one argument: a folder, a file, or a name in the tests folder.
func findTest(testsDir string, arg string) ([]harness.STest, error) {
	var path, err = filepath.Abs(arg)
	if err != nil {
		return nil, err
	}

	var info, statErr = os.Stat(path)
	if statErr != nil && testsDir != "" {
		path = filepath.Join(testsDir, filepath.FromSlash(strings.TrimSuffix(arg, ".lua")+".lua"))
		info, statErr = os.Stat(path)
	}
	if statErr != nil {
		return nil, fmt.Errorf("no test file or folder %s", arg)
	}

	if !info.IsDir() {
		var test, testErr = harness.NewTest(testsFolderOf(testsDir, path), path)
		return []harness.STest{test}, testErr
	}

	var entries, readErr = os.ReadDir(path)
	if readErr != nil {
		return nil, readErr
	}

	var tests []harness.STest
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".lua" || strings.HasPrefix(entry.Name(), "_") {
			continue
		}
		var test, testErr = harness.NewTest(testsFolderOf(testsDir, path), filepath.Join(path, entry.Name()))
		if testErr != nil {
			return nil, testErr
		}
		tests = append(tests, test)
	}

	return tests, nil
}

// testsFolderOf returns the tests folder a test path belongs to: the configured one when it is inside it, else the
// folder of the path itself.
func testsFolderOf(testsDir string, path string) string {
	if testsDir != "" {
		if relative, err := filepath.Rel(testsDir, path); err == nil && !strings.HasPrefix(relative, "..") {
			return testsDir
		}
	}

	var info, err = os.Stat(path)
	if err == nil && info.IsDir() {
		return path
	}

	return filepath.Dir(path)
}
