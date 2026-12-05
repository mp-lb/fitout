# Fitout spec

Status: draft for v1.

## Problem

Setting up a new workstation means installing desktop apps, CLI tools and
language runtimes from several sources. Tools exist for each part (Homebrew,
Flatpak, mise), but nothing ties them together across macOS and Linux in one
readable list that a person or an agent can edit.

## Goals

- One manifest declares the apps and tools a workstation should have.
- One command on a fresh machine installs Fitout, asks which apps you want, and
  sets everything up.
- Agents manage the machine through the CLI: installing something means adding
  it to the manifest and applying it, so the manifest never drifts from reality.
- Fitout does as little as possible itself. It translates and delegates.

## Non-goals

- Replacing Homebrew, Flatpak or mise, or reimplementing installs, upgrades,
  detection or cleanup.
- Shell choice, shell themes, dotfiles and desktop preferences. Those belong to
  the user's own setup.
- Fleet management for IT teams (MDM).
- Windows, for now.

## How it works

1. Read the manifest and select entries for the current OS.
2. On first run, ask which apps to install and save the choice per machine.
3. Write a temporary Brewfile from the chosen entries and run `brew bundle`.
4. Ensure mise is installed and activated in the user's shell, then run
   `mise install` for the global runtimes.
5. Print links for apps with no automated method on this OS, and for any that
   failed.

| Area | Delegated to |
|---|---|
| Desktop apps, macOS | Homebrew casks |
| Desktop apps, Linux | Flatpak entries in a Brewfile (Flathub or a vendor remote) |
| CLI tools | Homebrew formulae |
| Runtimes | mise, using its own config file |
| Anything else | A manual link |

Homebrew on Linux supports `flatpak` entries in Brewfiles from v5.0.4.

## Manifest

```yaml
apps:
  obs-studio:
    name: OBS Studio
    url: https://obsproject.com/download
    macos: { cask: obs }
    linux: { flatpak: com.obsproject.Studio }

  ladybird:
    name: Ladybird
    url: https://ladybird.org
    linux:
      flatpak: org.ladybird.Ladybird
      remote: ladybird
      remote_url: https://flatpak.ladybird.org/repo/

  comfyui:
    name: ComfyUI
    url: https://www.comfy.org/download
    # No macos or linux entry: manual on both.

tools:
  - ripgrep        # Homebrew formula, same name on every OS
```

Rules:

- Every app has a `name` and a `url`.
- Each platform entry maps to exactly one Brewfile line, so a user can always
  fall back to plain Homebrew.
- A platform with no entry means a manual install on that platform.
- Runtimes are not in this manifest. They stay in mise's global config, which is
  already declarative.

## Commands

| Command | Does |
|---|---|
| `fitout apply` | Make the machine match the manifest and saved choices. Asks on first run |
| `fitout add <app>` | Add an app to the manifest and apply it |
| `fitout remove <app>` | Remove an app from the manifest and uninstall it |
| `fitout status` | Show declared apps and whether each is installed |
| `fitout adopt` | Find apps installed outside Fitout and offer to record them (later) |

v1 ships `apply` and `add`. An MCP server may wrap the CLI later; the CLI comes
first because agents already use CLIs well.

## Install

Fitout ships as a single Go binary per OS and CPU on GitHub Releases, installed
with `curl … | sh`. A fresh machine needs nothing else first. Fitout installs
Homebrew and mise when they are missing. Steps that need `sudo` stop and ask the
user; Fitout never works around them.

## Open questions

- Does `brew bundle` install Flatpaks per user or system-wide, and can that be
  chosen?
- Where should the manifest and saved choices live by default?
- Should `add` look up packages itself (Flathub, casks), or require the IDs?
