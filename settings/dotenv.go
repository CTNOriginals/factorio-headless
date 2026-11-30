package settings

import (
	"errors"
	"io/fs"
	"os"
	"strings"
)

// TDotenv holds the variables of a .env file.
type TDotenv map[string]string

// readDotenv returns the variables of the .env file at path, which is empty when there is none.
func readDotenv(path string) (TDotenv, error) {
	var data, err = os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return TDotenv{}, nil
	}
	if err != nil {
		return nil, err
	}

	return parseDotenv(string(data)), nil
}

// parseDotenv reads lines of NAME=value. Blank lines, comments and lines without = are skipped, an "export "
// in front of the name is allowed and quotes around the value are taken off.
func parseDotenv(text string) TDotenv {
	var variables = TDotenv{}

	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		var name, value, found = strings.Cut(line, "=")
		if !found {
			continue
		}

		name = strings.TrimSpace(strings.TrimPrefix(name, "export "))
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}

		if name != "" {
			variables[name] = value
		}
	}

	return variables
}
