// Package harness writes the mod that runs a test file inside Factorio and reports how it went in the log.
package harness

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"factorio-headless/factorio"
)

// ModName is the name of the harness mod in the mods folder.
const ModName = "factorio-headless-test"

// The lines the harness logs when a test ends, followed by the test name.
const (
	PassMarker = "FACTORIO-HEADLESS PASS "
	FailMarker = "FACTORIO-HEADLESS FAIL "
)

// StartTick is the tick interval the test starts on, which gives the scenario time to set up and the player to join.
const StartTick = 10

//go:embed control.lua
var control string

// STest is one test file.
type STest struct {
	// Name is the path of the file in its tests folder, without .lua, like inputs/cost
	Name string
	// File is the path of the test file
	File string
	// Dir is the tests folder it is in, which is copied along so tests can require shared files
	Dir string
}

// NewTest returns the test of a file in a tests folder.
func NewTest(dir string, file string) (STest, error) {
	var test = STest{Dir: dir, File: file}

	var relative, err = filepath.Rel(dir, file)
	if err != nil || strings.HasPrefix(relative, "..") {
		return test, fmt.Errorf("the test %s is not in its tests folder %s", file, dir)
	}

	test.Name = strings.TrimSuffix(filepath.ToSlash(relative), ".lua")
	// NOTE: Lua's require reads dots as folder separators, so a name with a dot could not be required
	if strings.Contains(test.Name, ".") {
		return test, fmt.Errorf("the test %s has a dot in its name, which Lua's require cannot load", file)
	}

	return test, nil
}

// module returns the name the harness requires the test by.
func (this STest) module() string {
	return "tests." + strings.ReplaceAll(this.Name, "/", ".")
}

// Write puts the harness mod for the test into the mods folder, replacing the one of an earlier test.
func Write(mods string, instance factorio.SInstance, dependency string, test STest) error {
	var folder = filepath.Join(mods, ModName)
	var err = os.RemoveAll(folder)
	if err != nil {
		return err
	}
	err = os.MkdirAll(folder, 0o755)
	if err != nil {
		return err
	}

	var info, jsonErr = json.MarshalIndent(map[string]any{
		"name":             ModName,
		"version":          "1.0.0",
		"title":            "factorio-headless test harness",
		"author":           "factorio-headless",
		"factorio_version": instance.Version.MajorMinor(),
		"dependencies":     []string{"base", dependency},
	}, "", "  ")
	if jsonErr != nil {
		return jsonErr
	}
	err = os.WriteFile(filepath.Join(folder, "info.json"), info, 0o644)
	if err != nil {
		return err
	}

	var replacer = strings.NewReplacer(
		"__TEST_NAME__", test.Name,
		"__TEST_MODULE__", test.module(),
		"__START_TICK__", strconv.Itoa(StartTick),
	)
	err = os.WriteFile(filepath.Join(folder, "control.lua"), []byte(replacer.Replace(control)), 0o644)
	if err != nil {
		return err
	}

	return copyLua(test.Dir, filepath.Join(folder, "tests"))
}

// copyLua copies the Lua files of a folder and its subfolders.
func copyLua(from string, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != from && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if entry.IsDir() || filepath.Ext(path) != ".lua" {
			return nil
		}

		var relative, relErr = filepath.Rel(from, path)
		if relErr != nil {
			return relErr
		}
		var target = filepath.Join(to, relative)

		var data, readErr = os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var mkdirErr = os.MkdirAll(filepath.Dir(target), 0o755)
		if mkdirErr != nil {
			return mkdirErr
		}

		return os.WriteFile(target, data, 0o644)
	})
}
