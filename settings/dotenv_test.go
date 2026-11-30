package settings

import "testing"

func TestParseDotenv(t *testing.T) {
	var text = "# comment\n" +
		"PROJECT_NAME=my-mod\n" +
		"\n" +
		"FACTORIO_DIR = C:/factorio\r\n" +
		"export FACTORIO_EXE=\"/opt/factorio/bin/x64/factorio\"\n" +
		"QUOTED='a b'\n" +
		"EMPTY=\n" +
		"not a variable\n" +
		"WITH_EQUALS=a=b\n"

	var expected = TDotenv{
		"PROJECT_NAME": "my-mod",
		"FACTORIO_DIR": "C:/factorio",
		"FACTORIO_EXE": "/opt/factorio/bin/x64/factorio",
		"QUOTED":       "a b",
		"EMPTY":        "",
		"WITH_EQUALS":  "a=b",
	}

	var parsed = parseDotenv(text)
	if len(parsed) != len(expected) {
		t.Fatalf("got %d variables, want %d: %v", len(parsed), len(expected), parsed)
	}
	for name, value := range expected {
		if parsed[name] != value {
			t.Errorf("%s = %q, want %q", name, parsed[name], value)
		}
	}
}
