# Fitout

Fitout sets up your computer the way you like it, and can put it back.

You write down what you want on your computer in one file: your apps, your
tools, your settings. Fitout installs it all in one go. It shows you the plan
first, asks its questions up front, then gets on with it while you do
something else. On a new computer, the same file gets you back to where you
were.

Every change Fitout makes is written down, so anything it did can be undone,
one app at a time or all at once. Your computer is never left guessing what
came from where.

It works on Linux and macOS, using the package managers you'd use anyway
(Flatpak, Homebrew, mise and more). Anything they don't cover is a pair of
small scripts: one to set it up, one to take it away.

> Status: early development. See [the spec](docs/spec.md).

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/mp-lb/fitout/main/install.sh | sh
```

This downloads the latest release for your OS and CPU, checks its checksum and
puts `fitout` in `~/.local/bin` (set `FITOUT_INSTALL_DIR` to change that).

## Use

The file is called a manifest, and each thing in it is a layer.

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
