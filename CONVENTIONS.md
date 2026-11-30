# Conventions

## Package structure

Place code by what it needs to know.

| Package       | Holds                                                                                      |
|:--------------|:-------------------------------------------------------------------------------------------|
| `main`        | The entry point. It passes the commands to `cli.Run`, in the order of the help              |
| `cli`         | Commands, their flags and help. Knows nothing of Factorio                                  |
| `commands/*`  | One package per group of commands. Each exports its `cli.Definition`s, subcommands go in `Options` |
| `settings`    | Works out the project, install, mods source and working folder from flags, env and `.env`  |
| `project`     | The mod in its working tree, and `factorio-headless.json`                                  |
| `factorio`    | A Factorio install: its executable, data folder and version. Only read from                |
| `modinfo`     | `info.json`, versions and recognising mods in a mods folder                                |
| `workspace`   | The working folder: `config.ini`, the mods folder and the mod list                         |
| `harness`     | The mod that runs a test file inside Factorio                                              |
| `runner`      | Starting Factorio for a test or smoke run and reading the result                           |
| `rcon`        | The RCON client                                                                            |
| `save`        | Rewriting the scripts in a save                                                            |
| `logging`     | Sets up [clogger](https://codeberg.org/CTNOriginals/clogger) for the program, and colors through [colorizer](https://codeberg.org/CTNOriginals/colorizer) |

Dependencies run one way: `commands -> runner -> settings -> workspace, project, factorio -> modinfo`. `cli` and `logging` are used from anywhere and use nothing of the rest. A package never imports one that sits above it.

Nothing is specific to one mod or one machine. Paths come from the settings, never from where the binary is.

## Dependencies

Only modules by CTNOriginals are used, like clogger and colorizer. Use one of those instead of writing the same thing again. Any other dependency is agreed on first.

## Logging

Every package that logs makes its own logger: `var clog = logging.New("packagename")`. What the user reads goes through `Message`, details through `Debug`, which only shows with `--verbose`. Logs go to stderr. Results go to stdout with `fmt`, so they can be piped.

## Errors

Library packages return errors and never exit. Commands report them with `logging.Check(err)`, which exits with code 1. Errors are made with `errors.New` or `fmt.Errorf` and say what to do about them where that is known.

## Type prefixes

| Prefix | Kind |
|:-------|:-----|
| `S` | Struct |
| `M` | Map |
| `T` | Defined type or alias |
| `E` | Enum |
| `Fn` | Function type |

## Pointer vs value receivers

Use a pointer receiver if the method mutates anything, or if the type holds a mutex, a channel or a connection. Use a value receiver otherwise.

## Variable declarations

Give variables descriptive names. Single-character names are only for the loop counters `i`, `j` and `k`.

Use `var` instead of `:=`. `:=` is only used in `for range` loops and `if`-scoped declarations.

```go
var info, err = os.Stat(path)
if name := modinfo.EntryName(dir, entry); name != "" { }
```

## Receiver name

Always use `this`.

## String building

Use `strings.Builder` for anything more than a one-liner. Avoid `str +=`.

## Text

No regular expressions: use the `strings` package.

## Annotations

- `// NOTE: ` - Workarounds and non-obvious choices.
- `// TODO: ` - Incomplete features.
- `// BUG: ` - Known issues.
