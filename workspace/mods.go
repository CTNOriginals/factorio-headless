package workspace

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"factorio-headless/factorio"
	"factorio-headless/logging"
	"factorio-headless/modinfo"
	"factorio-headless/project"
)

var clog = logging.New("mods")

// SModBuild says how the mods folder of a run is put together.
type SModBuild struct {
	Factorio factorio.SInstance
	Project  project.SProject
	// Source is the mods folder the other mods and the mod list are copied from, "" for none
	Source string
	// Changes enable (true) or disable (false) mods over the copied mod list
	Changes map[string]bool
	// Extra are mods to enable that are written into the mods folder after the build, like the test harness
	Extra []string
}

// BuildMods rebuilds the mods folder: the mods of the source, the project from its working tree over them, and the
// mod list with the changes.
func (this SWorkspace) BuildMods(build SModBuild) error {
	var mods = this.Mods()
	var err = os.RemoveAll(mods)
	if err != nil {
		return err
	}
	err = os.MkdirAll(mods, 0o755)
	if err != nil {
		return err
	}

	if build.Source != "" {
		err = copySourceMods(build.Source, mods, build.Project.Name())
		if err != nil {
			return err
		}
	}

	if len(build.Project.Config.Deploy) > 0 {
		err = deployProject(build.Project, mods)
	} else {
		err = copyProject(build.Project, mods)
	}
	if err != nil {
		return err
	}

	var list, listErr = readModList(filepath.Join(mods, modListFile))
	if listErr != nil {
		return listErr
	}

	// NOTE: The required dependencies are turned on, so a project runs even when the player has them disabled
	var wanted = []string{build.Project.Name()}
	wanted = append(wanted, requiredDependencies(build.Project.Info)...)
	for _, name := range wanted {
		list.set(name, true)
	}
	// NOTE: Extra mods are written after the build, so they are not checked for
	for _, name := range build.Extra {
		list.set(name, true)
	}
	for name, enabled := range build.Changes {
		list.set(name, enabled)
		if enabled {
			wanted = append(wanted, name)
		}
	}

	err = checkInstalled(wanted, mods, build.Factorio)
	if err != nil {
		return err
	}

	return list.write(filepath.Join(mods, modListFile))
}

// copySourceMods copies the mods, mod list and mod settings of the source, without the project's own copies.
func copySourceMods(source string, mods string, projectName string) error {
	var entries, err = os.ReadDir(source)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		var from = filepath.Join(source, entry.Name())
		var to = filepath.Join(mods, entry.Name())

		if entry.Name() == modListFile || entry.Name() == "mod-settings.dat" {
			err = copyFile(from, to)
			if err != nil {
				return err
			}
			continue
		}

		var name = modinfo.EntryName(source, entry)
		if name == "" || name == projectName {
			continue
		}

		if !entry.IsDir() {
			err = copyFile(from, to)
		} else {
			// NOTE: Factorio refuses to start with a mod folder named other than name or name_version, like a backup copy
			var info, _ = modinfo.Read(from)
			if !modinfo.ValidFolderName(entry.Name(), info) {
				clog.Infof("skipped the mod folder %s, its name does not match its info.json", from)
				continue
			}
			err = os.CopyFS(to, os.DirFS(from))
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// deployProject runs the deploy command of the project, which has to put the mod into the mods folder.
func deployProject(mod project.SProject, mods string) error {
	var args = make([]string, len(mod.Config.Deploy))
	for i, arg := range mod.Config.Deploy {
		arg = strings.ReplaceAll(arg, "{mods}", filepath.ToSlash(mods))
		args[i] = strings.ReplaceAll(arg, "{project}", filepath.ToSlash(mod.Root))
	}

	clog.Messagef("Deploying %s with: %s", mod.Name(), strings.Join(args, " "))

	var command = exec.Command(args[0], args[1:]...)
	command.Dir = mod.Root
	command.Env = deployEnv()
	var output, err = command.CombinedOutput()
	clog.Debug(strings.TrimSpace(string(output)))
	if err != nil {
		return fmt.Errorf("the deploy command failed: %v\n%s", err, output)
	}

	var entries, readErr = os.ReadDir(mods)
	if readErr != nil {
		return readErr
	}
	var deployed = slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
		return modinfo.EntryName(mods, entry) == mod.Name()
	})
	if !deployed {
		return fmt.Errorf("the deploy command did not put %s into %s, it has to use {mods} as its target", mod.Name(), mods)
	}

	return nil
}

// deployEnv returns the environment of the deploy command.
//
// NOTE: A deploy command like make usually needs a unix shell. On windows that is often only there as part of Git
// for Windows, whose tools are not on the PATH outside of Git Bash, so they are added when no sh is found.
func deployEnv() []string {
	var env = os.Environ()
	if runtime.GOOS != "windows" {
		return env
	}
	if _, err := exec.LookPath("sh"); err == nil {
		return env
	}

	var git, err = exec.LookPath("git")
	if err != nil {
		return env
	}
	// git.exe is in Git/cmd or Git/bin, the tools are in Git/usr/bin
	var tools = filepath.Join(filepath.Dir(filepath.Dir(git)), "usr", "bin")
	if _, err := os.Stat(filepath.Join(tools, "sh.exe")); err != nil {
		return env
	}

	clog.Debugf("adding %s to the PATH of the deploy command for its shell", tools)
	return append(env, "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// copyProject copies the mod's source folder, without the files and folders that start with a dot.
func copyProject(mod project.SProject, mods string) error {
	if !modinfo.IsVersion(mod.Info.Version) {
		return fmt.Errorf("the version %q in %s is not a version, a mod that fills it in when it is built needs a deploy command in %s",
			mod.Info.Version, filepath.Join(mod.Source, "info.json"), project.ConfigFile)
	}

	clog.Messagef("Copying %s %s from %s", mod.Name(), mod.Info.Version, mod.Source)

	var target = filepath.Join(mods, mod.Name())
	var source = os.DirFS(mod.Source)
	return fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name != "." && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		var to = filepath.Join(target, filepath.FromSlash(name))
		if entry.IsDir() {
			return os.MkdirAll(to, 0o755)
		}

		return copyFile(filepath.Join(mod.Source, filepath.FromSlash(name)), to)
	})
}

// requiredDependencies returns the names of the mods a mod cannot run without.
func requiredDependencies(info modinfo.SInfo) []string {
	var names []string
	for _, dependency := range info.Dependencies {
		var fields = strings.Fields(dependency)
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "?", "(?)", "!":
			continue
		case "~":
			fields = fields[1:]
		}
		if len(fields) > 0 {
			names = append(names, fields[0])
		}
	}

	return names
}

// checkInstalled fails when a wanted mod is neither built in nor in the mods folder.
func checkInstalled(wanted []string, mods string, instance factorio.SInstance) error {
	var installed = instance.BuiltinMods()
	installed = append(installed, "core")

	var entries, err = os.ReadDir(mods)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if name := modinfo.EntryName(mods, entry); name != "" {
			installed = append(installed, name)
		}
	}

	var missing []string
	for _, name := range wanted {
		if !slices.Contains(installed, name) && !slices.Contains(missing, name) {
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	sort.Strings(missing)
	return fmt.Errorf("these mods are enabled but not installed: %s. Put them in the mods folder that is copied from, or disable them with --without",
		strings.Join(missing, ", "))
}

func copyFile(from string, to string) error {
	var data, err = os.ReadFile(from)
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(to), 0o755)
	if err != nil {
		return err
	}

	return os.WriteFile(to, data, 0o644)
}
