// Package modinfo reads the info.json of Factorio mods and recognises mods in a mods folder.
package modinfo

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SInfo is the part of an info.json that factorio-headless uses.
type SInfo struct {
	Name            string   `json:"name"`
	Version         string   `json:"version"`
	Title           string   `json:"title"`
	FactorioVersion string   `json:"factorio_version"`
	Dependencies    []string `json:"dependencies"`
}

// Read returns the info.json of the mod in dir.
func Read(dir string) (SInfo, error) {
	var info SInfo
	var path = filepath.Join(dir, "info.json")

	var data, err = os.ReadFile(path)
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(data, &info)
	if err != nil {
		return info, fmt.Errorf("%s: %v", path, err)
	}
	if info.Name == "" {
		return info, fmt.Errorf("%s has no name", path)
	}

	return info, nil
}

// TVersion is a mod or game version: major, minor and patch.
type TVersion [3]int

// ParseVersion reads a version like 2.1.25. Factorio versions always have three parts.
func ParseVersion(text string) (TVersion, error) {
	var version TVersion
	var parts = strings.Split(text, ".")
	if len(parts) != 3 {
		return version, fmt.Errorf("%q is not a version like 1.2.3", text)
	}

	for i, part := range parts {
		var number, err = strconv.Atoi(part)
		if err != nil || number < 0 {
			return version, fmt.Errorf("%q is not a version like 1.2.3", text)
		}
		version[i] = number
	}

	return version, nil
}

// IsVersion reports whether text is a version like 1.2.3.
func IsVersion(text string) bool {
	var _, err = ParseVersion(text)
	return err == nil
}

func (this TVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", this[0], this[1], this[2])
}

// MajorMinor returns the version a mod is made for, like 2.1.
func (this TVersion) MajorMinor() string {
	return fmt.Sprintf("%d.%d", this[0], this[1])
}

// EntryName returns the mod name of an entry in a mods folder, or "" when it is not a mod.
// A mod is a folder with an info.json, or a zip named name_version.zip.
func EntryName(modsDir string, entry fs.DirEntry) string {
	if entry.IsDir() {
		var info, err = Read(filepath.Join(modsDir, entry.Name()))
		if err != nil {
			return ""
		}
		return info.Name
	}

	var base, isZip = strings.CutSuffix(entry.Name(), ".zip")
	if !isZip {
		return ""
	}

	// NOTE: Mod names may contain underscores, so the version is what follows the last one
	var index = strings.LastIndex(base, "_")
	if index <= 0 || !IsVersion(base[index+1:]) {
		return ""
	}

	return base[:index]
}

// ValidFolderName reports whether Factorio accepts the folder of a mod: it has to be named name or name_version.
func ValidFolderName(folder string, info SInfo) bool {
	return folder == info.Name || folder == info.Name+"_"+info.Version
}
