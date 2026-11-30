// Package project finds the mod that is run and reads its factorio-headless.json.
package project

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"factorio-headless/modinfo"
)

// SProject is the mod that is run, as it is in its working tree.
type SProject struct {
	// Root is the folder of the checkout, where factorio-headless.json and .env are
	Root string
	// Source is the folder with info.json, which is Root or Root/src
	Source string
	Info   modinfo.SInfo
	Config SConfig
}

// in returns the mod in dir, which holds info.json itself or in src.
func in(dir string) (SProject, bool) {
	if info, err := modinfo.Read(filepath.Join(dir, "src")); err == nil {
		return SProject{Root: dir, Source: filepath.Join(dir, "src"), Info: info}, true
	}

	var info, err = modinfo.Read(dir)
	if err != nil {
		return SProject{}, false
	}

	// NOTE: When started inside src, the checkout is the folder above it
	var root = dir
	if filepath.Base(dir) == "src" {
		root = filepath.Dir(dir)
	}

	return SProject{Root: root, Source: dir, Info: info}, true
}

// Find returns the mod in dir. Without dir, the current folder and the folders above it are searched.
func Find(dir string) (SProject, error) {
	var found SProject
	var ok bool

	if dir != "" {
		var absolute, err = filepath.Abs(dir)
		if err != nil {
			return found, err
		}
		found, ok = in(absolute)
		if !ok {
			return found, fmt.Errorf("no mod in %s, it needs an info.json or src/info.json with a name", absolute)
		}
	} else {
		var current, err = os.Getwd()
		if err != nil {
			return found, err
		}
		for folder := current; !ok; folder = filepath.Dir(folder) {
			found, ok = in(folder)
			if !ok && folder == filepath.Dir(folder) {
				return found, fmt.Errorf("no mod in %s or above it, run from the folder of a mod or pass --project", current)
			}
		}
	}

	var config, err = readConfig(found.Root)
	if err != nil {
		return found, err
	}
	found.Config = config

	return found, nil
}

// Name returns the mod name from info.json.
func (this SProject) Name() string {
	return this.Info.Name
}

// Scenarios returns the names of the scenarios the mod ships.
func (this SProject) Scenarios() []string {
	var dir = filepath.Join(this.Source, "scenarios")
	var entries, err = os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var names []string
	for _, entry := range entries {
		if isFile(filepath.Join(dir, entry.Name(), "control.lua")) {
			names = append(names, entry.Name())
		}
	}

	return names
}

// Scenario returns the scenario to load as mod/name. The requested one wins, then the one in the config. Without
// either it is the mod's scenario named after the mod, or its only one, and base/freeplay for a mod without scenarios.
func (this SProject) Scenario(requested string) (string, error) {
	if requested == "" {
		requested = this.Config.Scenario
	}
	if requested != "" {
		if !strings.Contains(requested, "/") {
			return this.Name() + "/" + requested, nil
		}
		return requested, nil
	}

	var names = this.Scenarios()
	if slices.Contains(names, this.Name()) {
		return this.Name() + "/" + this.Name(), nil
	}

	switch len(names) {
	case 0:
		return "base/freeplay", nil
	case 1:
		return this.Name() + "/" + names[0], nil
	}

	return "", fmt.Errorf("%s has more than one scenario (%s), pick one with --scenario or in %s",
		this.Name(), strings.Join(names, ", "), ConfigFile)
}

// Path returns a path of the project as it is given in the config: relative to the root, or absolute.
func (this SProject) Path(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(this.Root, filepath.FromSlash(path))
}

func isFile(path string) bool {
	var info, err = os.Stat(path)
	return err == nil && !info.IsDir()
}
