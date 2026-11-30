package cmdserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"factorio-headless/cli"
	"factorio-headless/logging"
	"factorio-headless/project"
	"factorio-headless/runner"
	"factorio-headless/settings"
)

var clog = logging.New("server")

type SOptions struct {
	Scenario string
	Save     string
	Port     int
	RconPort int
}

var options SOptions

var Server = cli.Definition{
	Name: "server",
	Description: []string{
		"Start a local server on the mod's scenario or a save, with RCON, until it is stopped",
		"",
		"The server only listens on 127.0.0.1, is not listed anywhere and does not pause without players.",
		"Talk to it with server rcon and quit it with server stop or Ctrl+C.",
		"In the shell it runs in the background, with its output in server.log in the working folder,",
		"and it is stopped when the shell ends.",
	},
	MaxArgs: 0,
	Flags: func(flags *flag.FlagSet) {
		settings.Flags(flags)
		runner.ModFlags(flags)
		flags.StringVar(&options.Scenario, "scenario", "",
			"the `scenario` to start, as mod/name (default: from "+project.ConfigFile+", else the mod's own, else base/freeplay)")
		flags.StringVar(&options.Save, "save", "", "load this save `file` instead of starting the scenario")
		flags.IntVar(&options.Port, "port", 34297, "the game `port`")
		flags.IntVar(&options.RconPort, "rcon-port", 27115, "the RCON `port`")
	},
	Options: cli.TList{&Rcon, &Stop},
	Execute: execute,
}

func execute(args []string) int {
	// NOTE: Checked first, since building the mods folder fails while the running server uses it
	if isRunning() {
		clog.Error("the server of this shell is still running, stop it with server stop first")
		return cli.ExitFail
	}

	var loaded, err = settings.Load()
	logging.Check(err)

	var load []string
	if options.Save != "" {
		var save, absErr = filepath.Abs(options.Save)
		logging.Check(absErr)
		load = []string{"--start-server", save}
	} else {
		var scenario, scenarioErr = loaded.Project.Scenario(options.Scenario)
		logging.Check(scenarioErr)
		load = []string{"--start-server-load-scenario", scenario}
	}

	logging.Check(runner.Prepare(loaded))

	var workspace = loaded.Workspace
	var state = SState{
		Address:  fmt.Sprintf("127.0.0.1:%d", options.RconPort),
		Password: newPassword(),
	}
	logging.Check(writeServerSettings(workspace.ServerSettings(), loaded.Project.Name()))
	logging.Check(writeState(workspace.ServerState(), state))

	var serverArgs = append(load,
		"--server-settings", workspace.ServerSettings(),
		"--bind", fmt.Sprintf("127.0.0.1:%d", options.Port),
		"--rcon-bind", state.Address,
		"--rcon-password", state.Password,
	)

	clog.Messagef("Starting the server with Factorio %s, RCON on %s", loaded.Factorio.Version, state.Address)

	var server = loaded.Factorio.Command(context.Background(), workspace.FactorioArgs(serverArgs...)...)
	if cli.Interactive {
		return startInBackground(server, workspace)
	}
	defer os.Remove(workspace.ServerState())

	server.Stdin = os.Stdin
	server.Stdout = os.Stdout
	server.Stderr = os.Stderr
	err = server.Run()

	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode()
	}
	logging.Check(err)

	return cli.ExitOk
}

func newPassword() string {
	var secret = make([]byte, 16)
	var _, err = rand.Read(secret)
	logging.Check(err)

	return hex.EncodeToString(secret)
}

// writeServerSettings writes the settings of a local server: not listed anywhere, and not paused without players.
func writeServerSettings(path string, name string) error {
	var data, err = json.MarshalIndent(map[string]any{
		"name":                      "factorio-headless " + name,
		"description":               "local test server",
		"tags":                      []string{},
		"max_players":               0,
		"visibility":                map[string]bool{"public": false, "lan": false},
		"require_user_verification": false,
		"auto_pause":                false,
		"autosave_interval":         10,
	}, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
