// factorio-headless runs Factorio mods headless, for automated tests and a local server to talk to over RCON.
//
// It runs from inside a mod project and is given where Factorio is and a working folder outside the project.
// Everything Factorio writes goes to that working folder, apart from the install and from the player's own game.
package main

import (
	"os"

	"factorio-headless/cli"
	cmdinfo "factorio-headless/commands/info"
	cmdserver "factorio-headless/commands/server"
	cmdtest "factorio-headless/commands/test"
	cmdupgrade "factorio-headless/commands/upgrade"
)

// version is set when building, see the Makefile.
var version = "dev"

func main() {
	cli.Version = version
	cli.About = cli.Program + " runs Factorio mods headless: automated tests, and a local server to talk to over RCON."

	// NOTE: The commands are listed in the order of the help
	os.Exit(cli.Run(os.Args[1:],
		&cmdtest.Test,
		&cmdtest.Smoke,
		&cmdserver.Server,
		&cmdupgrade.Upgrade,
		&cmdinfo.Info,
	))
}
