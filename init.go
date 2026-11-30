package main

// NOTE: The commands add themselves to cli.List in their init, in the order they are imported here, which is the
// order of the help.
import (
	_ "factorio-headless/commands/info"
	_ "factorio-headless/commands/test"
)
