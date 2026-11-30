package modinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseVersion(t *testing.T) {
	var valid = map[string]TVersion{
		"2.1.25":  {2, 1, 25},
		"0.0.0":   {0, 0, 0},
		"10.20.3": {10, 20, 3},
	}
	for text, expected := range valid {
		var version, err = ParseVersion(text)
		if err != nil || version != expected {
			t.Errorf("ParseVersion(%q) = %v, %v, want %v", text, version, err, expected)
		}
	}

	for _, text := range []string{"", "1.2", "1.2.3.4", "$(VERSION)", "1.x.3", "1.-2.3"} {
		if IsVersion(text) {
			t.Errorf("IsVersion(%q) is true", text)
		}
	}
}

func TestEntryName(t *testing.T) {
	var dir = t.TempDir()
	var write = func(name string, content string) {
		var path = filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("flib_0.17.2.zip", "")
	write("factorissimo-2-notnotmelon_3.12.4.zip", "")
	write("my_mod_1.0.0.zip", "")
	write("mod-list.json", "{}")
	write("notes_old.zip", "")
	write("folder-mod/info.json", `{"name": "folder-mod", "version": "1.0.0"}`)
	write("not-a-mod/readme.txt", "")

	var expected = map[string]string{
		"flib_0.17.2.zip":                       "flib",
		"factorissimo-2-notnotmelon_3.12.4.zip": "factorissimo-2-notnotmelon",
		"my_mod_1.0.0.zip":                      "my_mod",
		"mod-list.json":                         "",
		"notes_old.zip":                         "",
		"folder-mod":                            "folder-mod",
		"not-a-mod":                             "",
	}

	var entries, err = os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if name := EntryName(dir, entry); name != expected[entry.Name()] {
			t.Errorf("EntryName(%s) = %q, want %q", entry.Name(), name, expected[entry.Name()])
		}
	}
}
