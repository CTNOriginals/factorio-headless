// Package save rewrites the scenario scripts inside Factorio saves.
//
// A save keeps its own copy of the scripts and locale of the scenario it was started from, which a mod update leaves
// as they were. Upgrading writes a copy of the save with the scripts and locale of the mod's scenario instead.
// Everything else in the save (the map, the script data, other level files) is copied over unchanged.
package save

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

// IsScenarioFile is true for the files of a save that are replaced, by their path inside the save's folder.
func IsScenarioFile(name string) bool {
	return strings.HasSuffix(name, ".lua") || strings.HasPrefix(name, "locale/")
}

// SUpgrade says which save to upgrade with which scenario.
type SUpgrade struct {
	From string
	To   string
	// Scenario is the folder with the new scripts
	Scenario string
	// ModName is the mod the save's control.lua has to mention, unless Force is set
	ModName string
	Force   bool
}

// Upgrade writes the upgraded copy of the save. It never overwrites a file and leaves the original as it is.
func Upgrade(upgrade SUpgrade) error {
	var original, err = zip.OpenReader(upgrade.From)
	if err != nil {
		return err
	}
	defer original.Close()

	var folder, folderErr = rootFolder(original)
	if folderErr != nil {
		return folderErr
	}

	// NOTE: This stops the scripts of a save of another scenario from being replaced
	if !upgrade.Force {
		var mentions, mentionErr = mentionsMod(original, folder, upgrade.ModName)
		if mentionErr != nil {
			return mentionErr
		}
		if !mentions {
			return fmt.Errorf("the control.lua of %s does not mention %s, pass --force if it is a save of its scenario",
				upgrade.From, upgrade.ModName)
		}
	}

	var target, createErr = os.OpenFile(upgrade.To, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if createErr != nil {
		return createErr
	}

	err = writeUpgraded(target, original, folder, upgrade.Scenario)
	var closeErr = target.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(upgrade.To)
	}

	return err
}

func writeUpgraded(target io.Writer, original *zip.ReadCloser, folder string, scenario string) error {
	var writer = zip.NewWriter(target)

	for _, file := range original.File {
		var name, inFolder = strings.CutPrefix(file.Name, folder+"/")
		if inFolder && IsScenarioFile(name) {
			continue
		}
		var err = writer.Copy(file)
		if err != nil {
			return err
		}
	}

	var source = os.DirFS(scenario)
	var err = fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !IsScenarioFile(name) {
			return walkErr
		}

		var data, readErr = fs.ReadFile(source, name)
		if readErr != nil {
			return readErr
		}
		var added, addErr = writer.Create(path.Join(folder, name))
		if addErr != nil {
			return addErr
		}
		var _, writeErr = added.Write(data)
		return writeErr
	})
	if err != nil {
		return err
	}

	return writer.Close()
}

// rootFolder returns the folder that everything in a save is in.
func rootFolder(save *zip.ReadCloser) (string, error) {
	for _, file := range save.File {
		if folder, name, found := strings.Cut(file.Name, "/"); found && name == "control.lua" {
			return folder, nil
		}
	}

	return "", errors.New("the save has no control.lua, it is not a Factorio save")
}

// mentionsMod reports whether the control.lua of a save uses files of the mod.
func mentionsMod(save *zip.ReadCloser, folder string, name string) (bool, error) {
	for _, file := range save.File {
		if file.Name != folder+"/control.lua" {
			continue
		}

		var reader, err = file.Open()
		if err != nil {
			return false, err
		}
		var data, readErr = io.ReadAll(reader)
		reader.Close()
		if readErr != nil {
			return false, readErr
		}

		return strings.Contains(string(data), "__"+name+"__"), nil
	}

	return false, nil
}
