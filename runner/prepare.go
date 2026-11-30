package runner

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"factorio-headless/settings"
	"factorio-headless/workspace"
)

// SModOptions are the flags that turn mods on or off for one run.
type SModOptions struct {
	With    []string
	Without []string
}

var ModOptions SModOptions

// ModFlags adds --with and --without to the flags of a command.
func ModFlags(flags *flag.FlagSet) {
	// NOTE: The other flags are reset to their default when they are defined, these lists have to be reset by hand
	// so a command in the shell does not keep the mods of the one before it
	ModOptions = SModOptions{}

	flags.Func("with", "enable these `mods`, separated by commas", func(value string) error {
		ModOptions.With = append(ModOptions.With, splitList(value)...)
		return nil
	})
	flags.Func("without", "disable these `mods`, separated by commas, like space-age,quality", func(value string) error {
		ModOptions.Without = append(ModOptions.Without, splitList(value)...)
		return nil
	})
}

func splitList(value string) []string {
	var names []string
	for _, name := range strings.Split(value, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}

	return names
}

// Prepare writes the config of the working folder and builds its mods folder, with extra mods like the harness.
// The mods are changed by the project config first and by the flags after it.
func Prepare(loaded settings.SSettings, extra ...string) error {
	// NOTE: A running server uses the mods folder, which cannot be rebuilt under it
	if _, err := os.Stat(loaded.Workspace.ServerState()); err == nil {
		return fmt.Errorf("a server is running in %s, stop it with server stop first (or delete %s if it is not running)",
			loaded.Workspace.Dir, loaded.Workspace.ServerState())
	}

	var err = loaded.Workspace.Prepare(loaded.Factorio)
	if err != nil {
		return err
	}

	var changes = map[string]bool{}
	for name, enabled := range loaded.Project.Config.Mods {
		changes[name] = enabled
	}
	for _, name := range ModOptions.With {
		changes[name] = true
	}
	for _, name := range ModOptions.Without {
		changes[name] = false
	}

	return loaded.Workspace.BuildMods(workspace.SModBuild{
		Factorio: loaded.Factorio,
		Project:  loaded.Project,
		Source:   loaded.ModsSource,
		Changes:  changes,
		Extra:    extra,
	})
}
