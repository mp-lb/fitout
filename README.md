# Fitout

Set up a workstation from one file, and undo it.

A manifest lists layers: apps, tools, runtimes, settings and custom steps. Each
has an up and a down. Fitout plans everything first, asks once, then runs;
every change is recorded, logged and reversible. Package managers (Flatpak,
Homebrew, mise) do the hard parts, and custom kinds are plain `up.sh` /
`down.sh` scripts.

> Status: early development. See [the spec](docs/spec.md).

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/mp-lb/fitout/main/install.sh | sh
```

This downloads the latest release for your OS and CPU, checks its checksum and
puts `fitout` in `~/.local/bin` (set `FITOUT_INSTALL_DIR` to change that).

## Use

```bash
fitout install                    # bring up what you choose (alias: apply)
fitout install --only apps        # by id or tag, plus what they need
fitout install --dry-run          # show the plan, change nothing
fitout uninstall --only signal    # take a layer down (and what needs it)
fitout uninstall                  # everything, back to how it was
fitout status                     # chosen, up or down
fitout log                        # history of every change
fitout docs                       # what Fitout does and how to use it
fitout add obs-studio --name "OBS Studio" --url https://obsproject.com/download \
  --cask obs --flatpak com.obsproject.Studio
```

Fitout uses the manifest you last installed from, so after the first
`fitout install --file PATH` no command needs `--file`. Otherwise it's
`~/.config/fitout/fitout.yaml`, or `FITOUT_FILE`.

`fitout docs` prints the built-in docs: the manifest format, every kind and
its parameters (`fitout docs kinds`), and writing your own kind.

## Releases

Pushing a `v*` tag builds binaries for macOS and Linux (amd64 and arm64) with
GoReleaser and publishes them to GitHub Releases.

## Development

```bash
mise install        # installs the pinned Go
mise run check      # format check, vet, tests
mise run install    # build and link to ~/.local/bin/fitout
```
