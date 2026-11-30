# factorio-headless

factorio-headless runs a Factorio mod headless from inside its project. It runs the mod's Lua tests, each in a new game of its scenario, and it starts a local server that you can send Lua to over RCON.

Nothing is ever copied into the project. You pass in where Factorio is and a working folder outside the project, and everything Factorio needs or writes (its config, log, saves and the mods folder it runs with) lives there. The install itself is only read, and your own game, saves and mod settings stay as they are.

## Installation

You need [Go](https://go.dev/dl/) 1.27.1 or newer.

```sh
git clone --recurse-submodules https://github.com/CTNOriginals/factorio-headless.git
cd factorio-headless
make build      # build/factorio-headless(.exe)
make install    # or into your Go bin folder
```

### As a submodule of a mod

To keep it with a mod, add it as a git submodule and build it inside the submodule. The binary stays in the submodule's own `build/` folder, so nothing is added to the mod project:

```sh
git submodule add https://github.com/CTNOriginals/factorio-headless.git .factorio-headless
git submodule update --init --recursive .factorio-headless
make -C .factorio-headless build
```

Then run it from the mod's root:

```sh
.factorio-headless/build/factorio-headless test
```

To skip the build, `go run -C .factorio-headless . test` compiles and runs it in one step, which is only slow the first time. It runs from inside the submodule, so relative paths you pass on the command line, like `--data` or a test file, are read from the submodule's folder. Paths in `.env` and test names without a path work as usual.

## Setup

factorio-headless needs to know where Factorio is. Each setting comes from its flag, else the environment, else the `.env` file in the project root:

| Flag             | Variable                 | Meaning                                                                                  |
|------------------|--------------------------|------------------------------------------------------------------------------------------|
| `--factorio`     | `FACTORIO_DIR`           | The Factorio folder. The executable is found in it, at `bin/x64/factorio(.exe)`          |
| `--factorio-exe` | `FACTORIO_EXE`           | The executable, when it is not in the Factorio folder                                    |
| `--mods`         | `FACTORIO_MOD_DIR`       | The mods folder to copy the other mods from. By default the `mods` folder of the Factorio folder, if it has one |
| `--project`      | `FACTORIO_PROJECT`       | The mod. By default the current folder or a folder above it                              |
| `--data`         | `FACTORIO_HEADLESS_DATA` | The working folder, required. It has to be outside the project, like a folder next to the Factorio install |

A standalone (zip) install needs `FACTORIO_DIR` and a working folder:

```sh
# .env in the mod project
FACTORIO_DIR=C:/games/factorio
FACTORIO_HEADLESS_DATA=C:/games/factorio-headless/my-mod
```

The working folder is refused when it is inside the project, so no copies of mods or game files can end up in it.

For a Steam install, set `FACTORIO_EXE` to the executable in the Steam library, and `FACTORIO_MOD_DIR` to the mods folder you want to copy from. factorio-headless does not look in the user data folder (`%APPDATA%\Factorio`, `~/.factorio`) unless you point it there.

Run `factorio-headless info` to see what it found.

The mod is found from the folder you run it in: a folder with `info.json`, or with `src/info.json`.

## The project config

The settings that are the same for everyone who works on a mod go into `factorio-headless.json` in the project root, which is meant to be committed. Every field is optional:

```json
{
  "scenario": "my-mod/my-scenario",
  "tests": "tests/headless",
  "deploy": ["make", "deploy", "FACTORIO_MOD_DIR={mods}"],
  "mods": { "space-age": false, "flib": true },
  "ticks": 600,
  "timeout": 300
}
```

| Field      | Meaning                                                                                                   |
|------------|-----------------------------------------------------------------------------------------------------------|
| `scenario` | The scenario to load, as `mod/name`. By default the mod's scenario named after the mod, else its only one, else `base/freeplay` |
| `tests`    | The tests folder, relative to the project root                                                            |
| `deploy`   | A command that builds the mod into the mods folder, see below                                            |
| `mods`     | Mods to enable (`true`) or disable (`false`), over the mod list that is copied                            |
| `ticks`    | How many ticks a test has to finish in, and how long `smoke` runs                                          |
| `timeout`  | Seconds before a run of Factorio is stopped                                                               |

### The mods folder

Every run rebuilds the `mods` folder of the working folder:

1. The mods, `mod-list.json` and `mod-settings.dat` are copied from the mods folder to copy from, leaving out the mod's own copies.
2. The mod is put in from its working tree. Without `deploy` its folder is copied, leaving out what starts with a dot. With `deploy`, the command is run in the project root, with `{mods}` replaced by the mods folder and `{project}` by the project root. Use it for a mod that has to be built first, like one that fills in its version.
3. The mod list enables the mod and its required dependencies, then applies `mods` from the config, then `--with` and `--without`.

A run stops early when a mod it needs is not installed, and says which.

## Tests

A test is a Lua file that returns a function. It runs once the scenario has set up and has a player, and it fails by raising an error:

```lua
-- tests/headless/floor.lua
return function()
	local player = assert(game.players[1], "no player")
	assert(player.surface.name == "nauvis", "player is on " .. player.surface.name)
end
```

A test that needs time returns a function from it, which runs every tick until it returns `true`:

```lua
return function()
	local start = game.tick
	return function()
		return game.tick >= start + 60
	end
end
```

A test runs in the Lua state of a separate harness mod, not in the scenario's. It can reach the mod through `remote.call` and the game state. Files in the tests folder that start with `_` are not run as tests, and tests can require them, like `require("tests._helpers")`.

```sh
factorio-headless test                    # every test in the tests folder
factorio-headless test floor inputs.lua   # by name or path
factorio-headless test --without space-age,quality
```

Each test gets a new game. The result of every test is printed, and the full output of each run is kept in `logs/` of the working folder. The command exits with 1 when a test failed.

`factorio-headless smoke` loads the scenario and runs it for the ticks, without test files. It passes when Factorio does not fail.

## Server

```sh
factorio-headless server                                    # blocks, quit with server stop or Ctrl+C
factorio-headless server rcon "rcon.print(game.tick)"  # in another terminal
factorio-headless server rcon --raw /players
factorio-headless server stop
```

The server listens on `127.0.0.1` only, on port 34297 and RCON port 27115 (`--port`, `--rcon-port`). `--save` loads a save instead of the scenario. The RCON password is new for every server and kept in the working folder.

## Upgrading saves

A save keeps the scripts of the scenario it was started from. `upgrade` writes a copy of a save with the scripts and locale of the mod's scenario, so you can try an old save with new code:

```sh
factorio-headless upgrade old.zip upgraded.zip
```

It never overwrites a file, and it refuses a save whose `control.lua` does not mention the mod unless you pass `--force`.

## Commands

| Command   | What it does                                                         |
|-----------|----------------------------------------------------------------------|
| `test`    | Run test files, each in a new game of the scenario                   |
| `smoke`   | Run the scenario for a while, which passes when nothing breaks       |
| `server`  | Start a local server with RCON                                       |
| `server rcon` | Run Lua on the running server                                  |
| `server stop` | Quit the running server                                        |
| `upgrade` | Write a copy of a save with the scripts of the mod's scenario        |
| `shell`   | Type commands at a prompt, one after another                         |
| `info`    | Show the project, install and folders the other commands would use   |

Put `help` after a command for its description, subcommands and flags, like `factorio-headless server help`. `--help` works anywhere, and `factorio-headless help server rcon` works too. `--verbose` prints all of Factorio's output.

Results (test results, rcon answers, `info`, help) go to stdout, everything else (progress, errors, debug output) to stderr, so `factorio-headless server rcon "..." > answer.txt` only captures the answer.

## The shell

`factorio-headless shell` gives a prompt where you type commands one after another, without the program name:

```
» test floor --without space-age
» server
» server rcon "rcon.print(game.tick)"
» help server
» exit
```

Everything works as on the command line. Text in double or single quotes stays one argument, so a Lua string can use the other kind of quote. A failing command prints its error and the shell keeps going. `exit`, `quit` or Ctrl+D leaves it.

In the shell, `server` runs in the background, with its output in `server.log` in the working folder, so you can keep typing `server rcon` and `server stop`. A server never outlives the shell: when the shell ends, it asks the server to quit and kills it if it has not quit after 15 seconds. Ctrl+C ends the shell and the server at once. While a server is running, commands that rebuild the mods folder, like `test`, refuse to run until it is stopped.

## Using it from a mod's Makefile

With factorio-headless as the `.factorio-headless` submodule, one target opens the shell, through the submodule's own `make run`:

```make
.PHONY: headless

headless: ##@test Open the factorio-headless shell
	$(MAKE) -C .factorio-headless run args=shell
```

`make headless` then gives the prompt. It compiles from source when it starts, so there is nothing to build first and an updated submodule is picked up right away. Go caches the build, so only the first start is slow.

It runs from inside the submodule, like `go run -C` above: relative paths you type are read from the submodule's folder, while the mod is still found from there and paths in `.env` work as usual. factorio-headless reads the `.env` itself, so the Makefile does not have to pass the settings on.

## Development

```sh
make help     # all targets
make build
make test     # go tests
make vet
```

The `.make` folder is the [.make](https://github.com/CTNOriginals/.make) submodule. See [CONVENTIONS.md](CONVENTIONS.md) for how the code is written, and [CHANGELOG.md](CHANGELOG.md) for what changed in each version.

Issues and the source are on [GitHub](https://github.com/CTNOriginals/factorio-headless).

## License

[BSD 3-Clause](LICENSE.md)
