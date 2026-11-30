package cmdserver

import (
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"factorio-headless/cli"
	"factorio-headless/workspace"
)

// stopTimeout is how long a server gets to quit by itself when the shell ends, before it is killed.
const stopTimeout = 15 * time.Second

// SBackground is a server the shell started, which never outlives the shell.
type SBackground struct {
	command *exec.Cmd
	// done is closed once the server has exited
	done chan struct{}
}

var background *SBackground

// isRunning reports whether the shell has a server that has not exited yet.
func isRunning() bool {
	if background == nil {
		return false
	}

	select {
	case <-background.done:
		return false
	default:
		return true
	}
}

// startInBackground starts the server and returns right away, with its output going to server.log.
func startInBackground(server *exec.Cmd, folder workspace.SWorkspace) int {
	var logPath = filepath.Join(folder.Dir, "server.log")
	var logFile, err = os.Create(logPath)
	if err != nil {
		os.Remove(folder.ServerState())
		clog.Error(err.Error())
		return cli.ExitFail
	}
	server.Stdout = logFile
	server.Stderr = logFile

	err = server.Start()
	if err != nil {
		logFile.Close()
		os.Remove(folder.ServerState())
		clog.Errorf("cannot start Factorio: %v", err)
		return cli.ExitFail
	}

	var started = &SBackground{command: server, done: make(chan struct{})}
	background = started
	cli.OnShellExit(stopBackground)

	go func() {
		var _ = started.command.Wait()
		logFile.Close()
		os.Remove(folder.ServerState())
		clog.Message("The server stopped")
		close(started.done)
	}()

	clog.Messagef("The server runs in the background, its output is in %s", logPath)
	clog.Message("It stops with server stop, and when the shell ends")
	return cli.ExitOk
}

// stopBackground asks the shell's server to quit and waits for it, killing it when it takes too long.
func stopBackground() {
	if !isRunning() {
		return
	}

	clog.Message("Stopping the server")
	if client, err := connect(); err == nil {
		var _ = client.Send("/quit")
		client.Close()
	}

	select {
	case <-background.done:
	case <-time.After(stopTimeout):
		var _ = background.command.Process.Kill()
		<-background.done
	}
}
