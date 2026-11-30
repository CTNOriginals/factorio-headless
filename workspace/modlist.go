package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const modListFile = "mod-list.json"

type SModListEntry struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// SModList is the mod-list.json of a mods folder.
type SModList struct {
	Mods []SModListEntry `json:"mods"`
}

// readModList returns the mod list at path, which is empty when there is none yet.
func readModList(path string) (SModList, error) {
	var list SModList

	var data, err = os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return list, nil
	}
	if err != nil {
		return list, err
	}

	err = json.Unmarshal(data, &list)
	if err != nil {
		return list, fmt.Errorf("%s: %v", path, err)
	}

	return list, nil
}

// set enables or disables a mod. A mod that is not listed is added, since Factorio enables the mods it finds that
// are not in the list.
func (this *SModList) set(name string, enabled bool) {
	for i := range this.Mods {
		if this.Mods[i].Name == name {
			this.Mods[i].Enabled = enabled
			return
		}
	}

	this.Mods = append(this.Mods, SModListEntry{Name: name, Enabled: enabled})
}

func (this SModList) write(path string) error {
	var data, err = json.MarshalIndent(this, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
