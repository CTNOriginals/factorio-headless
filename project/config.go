package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ConfigFile is the optional file in the root of a project with its settings, meant to be committed.
const ConfigFile = "factorio-headless.json"

// SConfig holds the settings of a project that are the same for everyone who works on it.
// The settings of a machine, like where Factorio is, come from flags and the environment instead.
type SConfig struct {
	// Scenario is the scenario to load, as mod/name or a name of the mod's own scenarios
	Scenario string `json:"scenario"`
	// Tests is the folder with the test files, relative to the project root
	Tests string `json:"tests"`
	// Deploy is a command that puts the mod into the mods folder, for a mod that has to be built first.
	// {mods} in an argument is replaced with the mods folder and {project} with the project root.
	Deploy []string `json:"deploy"`
	// Mods enables (true) or disables (false) mods over the mod list of the mods that are copied
	Mods map[string]bool `json:"mods"`
	// Ticks is how long a test may run before it fails, and how long a smoke run lasts
	Ticks int `json:"ticks"`
	// Timeout is the number of seconds before a run of Factorio is stopped
	Timeout int `json:"timeout"`
}

// readConfig returns the config in dir, which is empty when there is no config file.
func readConfig(dir string) (SConfig, error) {
	var config SConfig
	var path = filepath.Join(dir, ConfigFile)

	var data, err = os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, err
	}

	// NOTE: Unknown fields are refused so a typo in a setting does not go unnoticed
	var decoder = json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&config)
	if err != nil {
		return config, fmt.Errorf("%s: %v", path, err)
	}

	return config, nil
}
