package cmdupgrade

import (
	"flag"
	"path/filepath"
	"slices"
	"strings"

	"factorio-headless/cli"
	"factorio-headless/logging"
	"factorio-headless/save"
	"factorio-headless/settings"
)

var clog = logging.New("upgrade")

type SOptions struct {
	Scenario string
	Force    bool
}

var options SOptions

var def = cli.SCommand{
	Name:      "upgrade",
	Order:     6,
	Arguments: "<save.zip> <upgraded.zip>",
	Summary:   "Write a copy of a save with the scripts and locale of the mod's scenario",
	Description: []string{
		"A save keeps its own copy of the scripts of the scenario it was started from, so a save from an older",
		"version of the mod still runs the old scripts. The copy gets the scenario's current .lua and locale files,",
		"everything else is left as it was. The original save is not changed and no file is overwritten.",
	},
	MinArgs: 2,
	MaxArgs: 2,
	Flags: func(flags *flag.FlagSet) {
		flags.StringVar(&settings.Options.Project, "project", "", "the mod `folder` (default: the current folder or one above it)")
		flags.StringVar(&options.Scenario, "scenario", "", "the `scenario` of the mod to take the scripts from")
		flags.BoolVar(&options.Force, "force", false, "also upgrade a save whose control.lua does not mention the mod")
	},
	Execute: execute,
}

func init() {
	cli.Register(&def)
}

func execute(args []string) int {
	var loaded, err = settings.LoadProject()
	logging.Check(err)

	var mod = loaded.Project
	var scenario, scenarioErr = mod.Scenario(options.Scenario)
	logging.Check(scenarioErr)

	var owner, name, _ = strings.Cut(scenario, "/")
	if owner != mod.Name() || !slices.Contains(mod.Scenarios(), name) {
		logging.Fatalf("%s is not a scenario of %s, pick one of its own with --scenario", scenario, mod.Name())
	}

	logging.Check(save.Upgrade(save.SUpgrade{
		From:     args[0],
		To:       args[1],
		Scenario: filepath.Join(mod.Source, "scenarios", name),
		ModName:  mod.Name(),
		Force:    options.Force,
	}))
	clog.Messagef("Wrote %s with the scripts of %s, %s is unchanged", args[1], scenario, args[0])

	return cli.ExitOk
}
