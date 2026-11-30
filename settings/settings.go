// Package settings works out where everything is: the project, the Factorio install, the mods to copy and the
// working folder. A setting comes from its flag, else the environment, else the .env file of the project.
package settings

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"factorio-headless/factorio"
	"factorio-headless/logging"
	"factorio-headless/project"
	"factorio-headless/workspace"
)

// The environment variables of the settings. The names match the ones a mod's Makefile would use.
const (
	EnvProject    = "FACTORIO_PROJECT"
	EnvFactorio   = "FACTORIO_DIR"
	EnvExecutable = "FACTORIO_EXE"
	EnvMods       = "FACTORIO_MOD_DIR"
	EnvData       = "FACTORIO_HEADLESS_DATA"
)

// SOptions are the flags of the settings.
type SOptions struct {
	Project    string
	Factorio   string
	Executable string
	Mods       string
	Data       string
}

var clog = logging.New("settings")

// Options is filled in by the flags that Flags adds.
var Options SOptions

// Flags adds the flags of the settings to the flags of a command.
func Flags(flags *flag.FlagSet) {
	flags.StringVar(&Options.Project, "project", "",
		"the mod `folder`, holding info.json or src/info.json (env "+EnvProject+", default: the current folder or one above it)")
	flags.StringVar(&Options.Factorio, "factorio", "",
		"the Factorio `folder` (env "+EnvFactorio+")")
	flags.StringVar(&Options.Executable, "factorio-exe", "",
		"the Factorio `executable`, when it is not in the Factorio folder (env "+EnvExecutable+")")
	flags.StringVar(&Options.Mods, "mods", "",
		"the mods `folder` to copy the other mods from (env "+EnvMods+", default: mods in the Factorio folder)")
	flags.StringVar(&Options.Data, "data", "",
		"the working `folder` outside the project that Factorio writes to and the mods are copied to (env "+EnvData+", required)")
	flags.BoolVar(&logging.Verbose, "verbose", false, "print all of Factorio's output and what factorio-headless does")
}

// SSettings is everything a command works with.
type SSettings struct {
	Project   project.SProject
	Workspace workspace.SWorkspace
	Factorio  factorio.SInstance
	// ModsSource is the mods folder the other mods are copied from, "" for none
	ModsSource string

	dotenv TDotenv
}

// lookup returns a setting from its flag, the environment or the .env file, in that order. A relative path from
// the .env file is relative to the project root, other relative paths to the current folder.
func (this SSettings) lookup(flagValue string, name string) string {
	if flagValue != "" {
		return absolute(flagValue)
	}
	if value := os.Getenv(name); value != "" {
		return absolute(value)
	}
	if value := this.dotenv[name]; value != "" {
		if filepath.IsAbs(value) {
			return filepath.Clean(value)
		}
		return filepath.Join(this.Project.Root, value)
	}

	return ""
}

// isInside reports whether path is dir or a folder in it.
func isInside(dir string, path string) bool {
	var relative, err = filepath.Rel(dir, path)
	if err != nil {
		return false
	}

	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))
}

func absolute(path string) string {
	var result, err = filepath.Abs(path)
	if err != nil {
		return path
	}

	return result
}

// LoadProject finds the project and the working folder, which is all that the commands that do not start Factorio need.
func LoadProject() (SSettings, error) {
	var loaded SSettings

	var projectDir = Options.Project
	if projectDir == "" {
		projectDir = os.Getenv(EnvProject)
	}

	var found, err = project.Find(projectDir)
	if err != nil {
		return loaded, err
	}
	loaded.Project = found

	loaded.dotenv, err = readDotenv(filepath.Join(found.Root, ".env"))
	if err != nil {
		return loaded, err
	}

	// NOTE: The working folder holds copies of the install's mods and everything Factorio writes, so it is never
	// made up: it has to be passed in, and it may not be in the project
	var data = loaded.lookup(Options.Data, EnvData)
	if data == "" {
		return loaded, fmt.Errorf("the working folder is not set: pass --data, set %s, or put %s=... in %s. "+
			"It has to be a folder outside the project, like one next to the Factorio install",
			EnvData, EnvData, filepath.Join(found.Root, ".env"))
	}
	if isInside(found.Root, data) {
		return loaded, fmt.Errorf("the working folder %s is inside the project %s, it has to be outside of it", data, found.Root)
	}
	loaded.Workspace = workspace.New(data)

	clog.Debugf("project %s in %s, working folder %s", found.Name(), found.Root, data)
	return loaded, nil
}

// Load finds the project, the working folder, the Factorio install and the mods to copy.
func Load() (SSettings, error) {
	var loaded, err = LoadProject()
	if err != nil {
		return loaded, err
	}

	var factorioDir = loaded.lookup(Options.Factorio, EnvFactorio)
	var executable = loaded.lookup(Options.Executable, EnvExecutable)

	if executable == "" {
		if factorioDir == "" {
			return loaded, fmt.Errorf("where Factorio is is not set: pass --factorio, set %s, or put %s=... in %s",
				EnvFactorio, EnvFactorio, filepath.Join(loaded.Project.Root, ".env"))
		}
		executable, err = factorio.ExecutableIn(factorioDir)
		if err != nil {
			return loaded, fmt.Errorf("%v, pass --factorio-exe or set %s when it is somewhere else", err, EnvExecutable)
		}
	}

	loaded.Factorio, err = factorio.Find(executable)
	if err != nil {
		return loaded, err
	}

	loaded.ModsSource = loaded.lookup(Options.Mods, EnvMods)
	if loaded.ModsSource == "" && factorioDir != "" {
		var mods = filepath.Join(factorioDir, "mods")
		if info, err := os.Stat(mods); err == nil && info.IsDir() {
			loaded.ModsSource = mods
		}
	}

	// NOTE: Factorio would write into the mods folder it copies from if the working folder were the same folder
	if loaded.ModsSource != "" && filepath.Clean(loaded.ModsSource) == filepath.Clean(loaded.Workspace.Mods()) {
		return loaded, fmt.Errorf("the mods folder to copy from is the working folder's own %s", loaded.ModsSource)
	}

	clog.Debugf("factorio %s at %s, mods from %q", loaded.Factorio.Version, loaded.Factorio.Executable, loaded.ModsSource)
	return loaded, nil
}
