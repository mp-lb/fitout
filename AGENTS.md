# Fitout

Fitout sets up a workstation from one manifest of layers (apps, tools,
runtimes, settings, custom steps), each with an up and a down, on macOS and
Linux. Read [the spec](docs/spec.md) before changing behaviour.

## Principles

- Everything goes back. Every change is recorded before it's made, and down
  reverses exactly that. A layer isn't done until snapshot, up, down, diff
  comes out empty.
- Plan, then execute: every question comes first, then the run is unattended.
- The program is a set of adapters. Each kind implements `kinds.Kind`; the core
  (manifest, graph, plan, records, log) never knows what a Flatpak or an rpm
  is. Custom kinds are the same adapter written as scripts.
- Package managers do the hard parts. Fitout's core never downloads, unpacks or
  builds software; a kind that must (an rpm from a release) verifies it.
- Never install a backend silently (as 0.2 did with Homebrew).
- Every app has a `url`, so a manual install is always possible.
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
  - `manifest`: parsing (0.2 manifests stay valid), validation, editing
  - `kinds`: the adapters and their registry
  - `apply`: choose, plan, show, confirm, execute
  - `state`, `journal`, `graph`, `appdata`, `selection`: records, log, order,
    app-data scan, saved choices
