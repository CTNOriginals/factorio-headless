package settings

import (
	"path/filepath"
	"testing"
)

func TestIsInside(t *testing.T) {
	var project = filepath.Join("C:", "mods", "my-mod")

	var cases = map[string]bool{
		project:                                 true,
		filepath.Join(project, "work"):          true,
		filepath.Join(project, ".work", "mods"): true,
		filepath.Join(project, "..", "work"):    false,
		filepath.Join("C:", "mods", "my-mod2"):  false,
		filepath.Join("C:", "factorio", "work"): false,
	}
	for path, expected := range cases {
		if isInside(project, path) != expected {
			t.Errorf("isInside(%s, %s) is %v", project, path, !expected)
		}
	}
}
