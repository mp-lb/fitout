# Fitout

Set up a workstation from one file: apps, CLI tools and runtimes, on macOS and
Linux.

Fitout reads a small YAML manifest and hands the work to tools that already do
it well: Homebrew (`brew bundle`) installs apps and CLI tools, including
Flatpaks on Linux, and mise installs runtimes. Anything without a package gets a
link, so you can always install it by hand.

> Status: early development. See [the spec](docs/spec.md).

## Development

```bash
mise install        # installs the pinned Go
mise run check      # format check, vet, tests
mise run install    # build and link to ~/.local/bin/fitout
```
