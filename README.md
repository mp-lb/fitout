# Fitout

Set up a workstation from one file: apps, CLI tools and runtimes, on macOS and
Linux.

Fitout reads a small YAML manifest and hands the work to tools that already do
it well: Homebrew (`brew bundle`) installs apps and CLI tools, including
Flatpaks on Linux, and mise installs runtimes. Anything without a package gets a
link, so you can always install it by hand.

> Status: early development. See [the spec](docs/spec.md).

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/mp-lb/fitout/main/install.sh | sh
```

This downloads the latest release for your OS and CPU, checks its checksum and
puts `fitout` in `~/.local/bin` (set `FITOUT_INSTALL_DIR` to change that).

## Use

```bash
fitout apply                      # install tools, chosen apps and runtimes
fitout add obs-studio --name "OBS Studio" --url https://obsproject.com/download \
  --cask obs --flatpak com.obsproject.Studio
```

The manifest lives at `~/.config/fitout/fitout.yaml` unless you pass `--file`
or set `FITOUT_FILE`.

## Releases

Pushing a `v*` tag builds binaries for macOS and Linux (amd64 and arm64) with
GoReleaser and publishes them to GitHub Releases.

## Development

```bash
mise install        # installs the pinned Go
mise run check      # format check, vet, tests
mise run install    # build and link to ~/.local/bin/fitout
```
