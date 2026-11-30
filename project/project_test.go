package project

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindWithSrc(t *testing.T) {
	var root = t.TempDir()
	writeFile(t, filepath.Join(root, "src", "info.json"), `{"name": "my-mod", "version": "1.0.0"}`)
	writeFile(t, filepath.Join(root, "src", "scenarios", "my-mod", "control.lua"), "")
	writeFile(t, filepath.Join(root, ConfigFile), `{"tests": "tests"}`)

	for _, dir := range []string{root, filepath.Join(root, "src")} {
		var found, err = Find(dir)
		if err != nil {
			t.Fatal(err)
		}
		if found.Root != root || found.Name() != "my-mod" || found.Config.Tests != "tests" {
			t.Errorf("Find(%s) = root %s, name %s, tests %q", dir, found.Root, found.Name(), found.Config.Tests)
		}

		var scenario, scenarioErr = found.Scenario("")
		if scenarioErr != nil || scenario != "my-mod/my-mod" {
			t.Errorf("Scenario() = %q, %v", scenario, scenarioErr)
		}
	}
}

func TestScenario(t *testing.T) {
	var root = t.TempDir()
	writeFile(t, filepath.Join(root, "info.json"), `{"name": "plain", "version": "1.0.0"}`)

	var found, err = Find(root)
	if err != nil {
		t.Fatal(err)
	}

	var cases = map[string]string{
		"":                "base/freeplay",
		"lab":             "plain/lab",
		"base/freeplay":   "base/freeplay",
		"other-mod/arena": "other-mod/arena",
	}
	for requested, expected := range cases {
		if scenario, _ := found.Scenario(requested); scenario != expected {
			t.Errorf("Scenario(%q) = %q, want %q", requested, scenario, expected)
		}
	}

	writeFile(t, filepath.Join(root, "scenarios", "a", "control.lua"), "")
	writeFile(t, filepath.Join(root, "scenarios", "b", "control.lua"), "")
	if _, err := found.Scenario(""); err == nil {
		t.Error("a mod with two scenarios and none picked did not fail")
	}
}

func TestConfigRefusesUnknownFields(t *testing.T) {
	var root = t.TempDir()
	writeFile(t, filepath.Join(root, "info.json"), `{"name": "plain", "version": "1.0.0"}`)
	writeFile(t, filepath.Join(root, ConfigFile), `{"test": "tests"}`)

	if _, err := Find(root); err == nil {
		t.Error("a config with a misspelled field was accepted")
	}
}
