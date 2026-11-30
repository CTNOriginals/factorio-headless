package cmdserver

import (
	"flag"
	"fmt"
	"strings"

	"factorio-headless/cli"
	"factorio-headless/logging"
	"factorio-headless/settings"
)

var raw bool

var Rcon = cli.Definition{
	Name:      "rcon",
	Arguments: "<lua>",
	Description: []string{
		"Run Lua on the running server and print what it answers",
		"",
		"The Lua runs as a /silent-command, so it prints its answer with rcon.print, like:",
		"  " + cli.Program + " server rcon \"rcon.print(game.tick)\"",
		"With --raw the argument is sent as a console command as it is, like /help or /players.",
	},
	MinArgs: 1,
	MaxArgs: 1,
	Flags: func(flags *flag.FlagSet) {
		flags.StringVar(&settings.Options.Project, "project", "", "the mod `folder` whose server to reach")
		flags.StringVar(&settings.Options.Data, "data", "", "the working `folder` of that server")
		flags.BoolVar(&raw, "raw", false, "send the argument as a console command as it is")
	},
	Execute: executeRcon,
}

var Stop = cli.Definition{
	Name:        "stop",
	Description: []string{"Quit the running server"},
	MaxArgs:     0,
	Flags: func(flags *flag.FlagSet) {
		flags.StringVar(&settings.Options.Project, "project", "", "the mod `folder` whose server to stop")
		flags.StringVar(&settings.Options.Data, "data", "", "the working `folder` of that server")
	},
	Execute: executeStop,
}

func executeRcon(args []string) int {
	var client, err = connect()
	logging.Check(err)
	defer client.Close()

	if raw {
		var answer, commandErr = client.Command(args[0])
		logging.Check(commandErr)
		printAnswer(answer)
		return cli.ExitOk
	}

	// NOTE: A game with achievements answers its first Lua command with a warning and does not run it,
	// so an empty one goes first
	var _, warmupErr = client.Command("/silent-command do end")
	logging.Check(warmupErr)

	var answer, commandErr = client.Command("/silent-command " + args[0])
	logging.Check(commandErr)
	printAnswer(answer)

	return cli.ExitOk
}

func printAnswer(answer string) {
	if answer == "" {
		return
	}
	fmt.Print(answer)
	if !strings.HasSuffix(answer, "\n") {
		fmt.Println()
	}
}

func executeStop(args []string) int {
	var client, err = connect()
	logging.Check(err)
	defer client.Close()

	logging.Check(client.Send("/quit"))
	fmt.Println("Asked the server to quit")

	return cli.ExitOk
}
