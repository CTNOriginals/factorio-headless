package cmdinfo

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"factorio-headless/cli"
	"factorio-headless/logging"
	"factorio-headless/project"
	"factorio-headless/settings"
)

var clog = logging.New("info")

var def = cli.SCommand{
	Name:    "info",
	Order:   7,
	Summary: "Show the project, Factorio install and folders that the other commands would use",
	Description: []string{
		"Use it to check a setup: it reports what is missing without starting Factorio.",
	},
	MaxArgs: 0,
	Flags:   settings.Flags,
	Execute: execute,
}

func init() {
	cli.Register(&def)
}

func execute(args []string) int {
	var loaded, err = settings.LoadProject()
	logging.Check(err)

	var mod = loaded.Project
	var table = tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	var row = func(label string, value string) { fmt.Fprintf(table, "%s\t%s\n", label, value) }

	row("project", mod.Name()+" "+mod.Info.Version)
	row("root", mod.Root)
	row("source", mod.Source)
	row("config", configStatus(mod))
	if scenario, scenarioErr := mod.Scenario(""); scenarioErr == nil {
		row("scenario", scenario)
	} else {
		row("scenario", scenarioErr.Error())
	}
	row("tests", or(mod.Path(mod.Config.Tests), "none set"))
	row("deploy", or(strings.Join(mod.Config.Deploy, " "), "none, the source folder is copied"))
	row("working folder", loaded.Workspace.Dir)

	var full, loadErr = settings.Load()
	if loadErr != nil {
		row("factorio", logging.Red(loadErr.Error()))
		table.Flush()
		return cli.ExitFail
	}

	row("factorio", full.Factorio.Version.String())
	row("executable", full.Factorio.Executable)
	row("data", full.Factorio.Data)
	row("built-in mods", strings.Join(full.Factorio.BuiltinMods(), ", "))
	row("mods copied from", or(full.ModsSource, "none"))
	table.Flush()

	return cli.ExitOk
}

func configStatus(mod project.SProject) string {
	var path = mod.Path(project.ConfigFile)
	if _, err := os.Stat(path); err != nil {
		return "no " + project.ConfigFile + ", using the defaults"
	}

	return path
}

func or(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
