// factorio-headless runs Factorio mods headless, for automated tests and a local server to talk to over RCON.
//
// It runs from inside a mod project and is given where Factorio is. Everything Factorio writes stays in a working
// folder of the project, apart from the install and from the player's own game.
package main

import (
	"os"

	"factorio-headless/cli"
)

// version is set when building, see the Makefile.
var version = "dev"

func main() {
	cli.Version = version
	os.Exit(cli.Run(os.Args[1:]))
}
