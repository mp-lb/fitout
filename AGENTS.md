# Fitout

Fitout sets up a workstation from one file: apps, CLI tools and runtimes, on
macOS and Linux. Read [the spec](docs/spec.md) before changing behaviour.

## Principles

- Do as little as possible, but own the experience. Use package managers for
  the hard parts (building, downloading, dependency resolution): Homebrew for
  casks and CLI tools, Flatpak for Linux desktop apps, mise for runtimes.
- Replace thin wrappers when their defaults don't fit. For example, Fitout calls
  `flatpak install --user` itself because `brew bundle` only installs Flatpaks
  system-wide.
- Never download, unpack or build software itself. That line is where Fitout
  would start reimplementing a package manager.
- Every app has a `url`, so a manual install is always possible when automation
  fails.
- Keep the format free of anything specific to one company or person.

## Development

Go is pinned in `mise.toml`. Tasks:

- `mise run build` builds `bin/fitout`.
- `mise run install` builds and links it to `~/.local/bin/fitout`.
- `mise run check` checks formatting, then runs `go vet` and the tests.

Run `mise run check` before committing.

## Code organisation

- `cmd/fitout/` is the entry point only.
- `internal/` holds the packages. Keep one main function or type per file, named
  after it, and keep functions small.
