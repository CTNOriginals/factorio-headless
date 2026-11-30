// Package workspace manages the working folder: the folder Factorio writes to (config, log, saves, mods), apart from
// the install and from the player's own game.
package workspace

import (
	"os"
	"path/filepath"
	"strings"

	"factorio-headless/factorio"
)

// SWorkspace is the working folder of a project.
type SWorkspace struct {
	Dir string
}

func New(dir string) SWorkspace {
	return SWorkspace{Dir: dir}
}

// Mods is the mods folder Factorio runs with, rebuilt on every run.
func (this SWorkspace) Mods() string { return filepath.Join(this.Dir, "mods") }

// Config is the config.ini Factorio is started with.
func (this SWorkspace) Config() string { return filepath.Join(this.Dir, "config", "config.ini") }

// Log is the log Factorio writes on every run.
func (this SWorkspace) Log() string { return filepath.Join(this.Dir, "factorio-current.log") }

// Logs is the folder with the output of each test.
func (this SWorkspace) Logs() string { return filepath.Join(this.Dir, "logs") }

// ServerSettings is the server-settings.json the server is started with.
func (this SWorkspace) ServerSettings() string {
	return filepath.Join(this.Dir, "server-settings.json")
}

// ServerState is where a running server keeps its RCON address and password.
func (this SWorkspace) ServerState() string { return filepath.Join(this.Dir, "server.json") }

// Prepare makes the working folder and writes the config.ini that points Factorio at the install's data and at
// the working folder for everything it writes.
func (this SWorkspace) Prepare(instance factorio.SInstance) error {
	var err = os.MkdirAll(filepath.Dir(this.Config()), 0o755)
	if err != nil {
		return err
	}

	// NOTE: This keeps a project's working folder out of its own git status without a change to its .gitignore
	err = writeIfMissing(filepath.Join(this.Dir, ".gitignore"), "*\n")
	if err != nil {
		return err
	}

	var config strings.Builder
	config.WriteString("; Written by factorio-headless on every run\n")
	config.WriteString("[path]\n")
	config.WriteString("read-data=" + filepath.ToSlash(instance.Data) + "\n")
	config.WriteString("write-data=" + filepath.ToSlash(this.Dir) + "\n")
	config.WriteString("[general]\n")
	config.WriteString("locale=en\n")

	return os.WriteFile(this.Config(), []byte(config.String()), 0o644)
}

// FactorioArgs returns the arguments that make Factorio use the working folder, followed by args.
func (this SWorkspace) FactorioArgs(args ...string) []string {
	return append([]string{"--config", this.Config(), "--mod-directory", this.Mods()}, args...)
}

func writeIfMissing(path string, content string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}

	return os.WriteFile(path, []byte(content), 0o644)
}
