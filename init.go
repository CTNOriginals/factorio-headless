package main

// NOTE: The commands add themselves to cli.List in their init, this imports them
import (
	_ "factorio-headless/commands/info"
	_ "factorio-headless/commands/server"
	_ "factorio-headless/commands/test"
	_ "factorio-headless/commands/upgrade"
)
