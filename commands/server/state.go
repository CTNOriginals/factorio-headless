package cmdserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"factorio-headless/rcon"
	"factorio-headless/settings"
)

// SState is what a running server leaves in the working folder, so rcon and stop can reach it.
type SState struct {
	Address  string `json:"address"`
	Password string `json:"password"`
}

func writeState(path string, state SState) error {
	var data, err = json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

// connect logs in to the server of the project.
func connect() (*rcon.SClient, error) {
	var loaded, err = settings.LoadProject()
	if err != nil {
		return nil, err
	}

	var path = loaded.Workspace.ServerState()
	var data, readErr = os.ReadFile(path)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil, fmt.Errorf("no server of %s is running, start one with the server command", loaded.Project.Name())
	}
	if readErr != nil {
		return nil, readErr
	}

	var state SState
	err = json.Unmarshal(data, &state)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}

	return rcon.Dial(state.Address, state.Password)
}
