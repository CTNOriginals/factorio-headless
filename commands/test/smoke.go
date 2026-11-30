package cmdtest

import (
	"flag"

	"factorio-headless/cli"
	"factorio-headless/clog"
	"factorio-headless/runner"
	"factorio-headless/settings"
)

var smokeDef = cli.SCommand{
	Name:    "smoke",
	Order:   2,
	Summary: "Load the mod's scenario and run it for a while, which passes when nothing breaks",
	Description: []string{
		"This needs no test files: it catches errors while loading the mods and the scenario, and in the first ticks.",
	},
	MaxArgs: 0,
	Flags: func(flags *flag.FlagSet) {
		RunFlags(flags, "the `ticks` to run")
	},
	Execute: executeSmoke,
}

func init() {
	cli.Register(&smokeDef)
}

func executeSmoke(args []string) int {
	var loaded, err = settings.Load()
	log.Check(err)

	var run = NewRunner(loaded)
	log.Check(runner.Prepare(loaded))

	log.Infof("Running %s for %d ticks with Factorio %s", run.Scenario, run.Ticks, loaded.Factorio.Version)
	var result = run.Smoke()
	report(result)

	if !result.Passed {
		return cli.ExitFail
	}
	log.Info(clog.Green("PASSED"))
	return cli.ExitOk
}
