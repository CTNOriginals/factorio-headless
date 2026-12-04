# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- A mod with a recommended dependency (`+ some-mod`) failed every run with
  "these mods are enabled but not installed: +". Dependencies are now read
  with every prefix, also without a space after it, and with mod names that
  contain spaces.

## [0.2.0] - 2026-11-30

### Added

- `shell` gives a prompt to type commands at, one after another. A failing
  command does not end it.
- In the shell, `server` runs in the background and is stopped when the shell
  ends.

### Changed

- `test`, `smoke` and `server` refuse to run while a server is running in the
  working folder, instead of failing halfway through rebuilding its mods.
- The Makefile example in the README opens the shell instead of passing the
  command in `args`.

## [0.1.0] - 2026-11-30

### Added

- `test` runs the Lua test files of a mod, each in a new game of its
  scenario, and reports every result. Without arguments it runs the whole
  tests folder.
- `smoke` runs the scenario for a number of ticks without test files.
- `server` starts a local server with RCON, with `server rcon` to run Lua on
  it and `server stop` to quit it.
- `upgrade` writes a copy of a save with the scripts and locale of the mod's
  scenario.
- `info` shows the project, Factorio install and folders the other commands
  would use.
- Settings come from flags, the environment or the project's `.env`. Project
  settings that everyone shares go in `factorio-headless.json`.
- The working folder that Factorio writes to has to be passed in, and is
  refused inside the project, so nothing from Factorio or its mods is copied
  into a repository.
- `help` after a command prints its description, subcommands and flags as a
  tree. `--help` works anywhere.
- Results go to stdout and logs to stderr.
- Requires Go 1.27.1, for [clogger](https://codeberg.org/CTNOriginals/clogger).

[Unreleased]: https://github.com/CTNOriginals/factorio-headless/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/CTNOriginals/factorio-headless/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/CTNOriginals/factorio-headless/compare/v0.0.0...v0.1.0
