// Package factorio finds a Factorio install and runs it.
package factorio

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"factorio-headless/modinfo"
)

// SInstance is a Factorio install, only read from: its executable and its data folder with the built-in mods.
type SInstance struct {
	Executable string
	// Data is the folder that holds core, base and the other built-in mods
	Data    string
	Version modinfo.TVersion
}

// executableCandidates returns where the executable can be in a Factorio folder, for this platform.
func executableCandidates(dir string) []string {
	switch runtime.GOOS {
	case "windows":
		return []string{filepath.Join(dir, "bin", "x64", "factorio.exe")}
	case "darwin":
		return []string{
			filepath.Join(dir, "factorio.app", "Contents", "MacOS", "factorio"),
			filepath.Join(dir, "Contents", "MacOS", "factorio"),
		}
	}

	return []string{filepath.Join(dir, "bin", "x64", "factorio")}
}

// ExecutableIn returns the executable in a Factorio folder.
func ExecutableIn(dir string) (string, error) {
	var candidates = executableCandidates(dir)
	for _, candidate := range candidates {
		if isFile(candidate) {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("no factorio executable in %s, looked for %s", dir, strings.Join(candidates, ", "))
}

// Find returns the install of an executable. Its data folder is found next to the executable.
func Find(executable string) (SInstance, error) {
	var instance SInstance

	var absolute, err = filepath.Abs(executable)
	if err != nil {
		return instance, err
	}
	if !isFile(absolute) {
		return instance, fmt.Errorf("no factorio executable at %s", absolute)
	}
	instance.Executable = absolute

	// NOTE: bin/x64/factorio on windows and linux, factorio.app/Contents/MacOS/factorio on mac
	var binDir = filepath.Dir(absolute)
	var candidates = []string{
		filepath.Join(binDir, "..", "..", "data"),
		filepath.Join(binDir, "..", "data"),
	}
	for _, candidate := range candidates {
		if isFile(filepath.Join(candidate, "base", "info.json")) {
			instance.Data = filepath.Clean(candidate)
			break
		}
	}
	if instance.Data == "" {
		return instance, fmt.Errorf("no data folder with base/info.json next to %s", absolute)
	}

	var base, readErr = modinfo.Read(filepath.Join(instance.Data, "base"))
	if readErr != nil {
		return instance, readErr
	}
	instance.Version, err = modinfo.ParseVersion(base.Version)
	if err != nil {
		return instance, fmt.Errorf("the base mod in %s: %v", instance.Data, err)
	}

	return instance, nil
}

// BuiltinMods returns the names of the mods that come with the install, like base and space-age.
func (this SInstance) BuiltinMods() []string {
	var entries, err = os.ReadDir(this.Data)
	if err != nil {
		return nil
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "core" {
			continue
		}
		if info, err := modinfo.Read(filepath.Join(this.Data, entry.Name())); err == nil {
			names = append(names, info.Name)
		}
	}

	return names
}

// Command returns the command that runs Factorio with the arguments, stopped when the context ends.
func (this SInstance) Command(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, this.Executable, args...)
}

func isFile(path string) bool {
	var info, err = os.Stat(path)
	return err == nil && !info.IsDir()
}
