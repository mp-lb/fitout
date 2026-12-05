# Fitout

Fitout sets up a workstation from one file: apps, CLI tools and runtimes, on
macOS and Linux. Read [the spec](docs/spec.md) before changing behaviour.

## Principles

- Do as little as possible. Fitout translates its manifest into existing tools
  and lets them do the work: Homebrew (`brew bundle`) for apps and CLI tools,
  including Flatpak on Linux, and mise for runtimes.
- Never reimplement what those tools already do (installing, upgrading,
  detecting installed packages, cleanup).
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
