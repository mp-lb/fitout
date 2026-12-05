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
- Fitout does as little as possible itself. Package managers do the hard parts
  (building, downloading, dependencies). Fitout owns the experience and replaces
  thin wrappers when their defaults don't fit.

## Non-goals

- Downloading, unpacking or building software itself. That is a package
  manager's job.
- Shell choice, shell themes, dotfiles and desktop preferences. Those belong to
  the user's own setup.
- Fleet management for IT teams (MDM).
- Windows, for now.

## How it works

1. Read the manifest and select entries for the current OS.
2. On first run, ask which apps to install and save the choice per machine.
3. Install CLI tools and Homebrew apps with `brew bundle`, from a temporary
   Brewfile.
4. On Linux, install Flatpak apps per user with `flatpak install --user`,
   skipping any already installed for the user or system-wide.
5. Run `mise install` for the global runtimes.
6. Print links for apps with no automated method on this OS, and for any that
   failed.

| Area | Delegated to |
|---|---|
| Desktop apps, macOS | Homebrew casks via `brew bundle` |
| Desktop apps, Linux | `flatpak install --user` (Flathub, or a vendor `.flatpakref`) |
| CLI tools | Homebrew formulae via `brew bundle` |
| Runtimes | mise, using its own config file |
| Anything else | A manual link |

Why Fitout calls Flatpak itself: `brew bundle` supports Flatpak entries (from
Homebrew 5.0.4), but always installs system-wide, which needs admin approval for
every install, and adds bare repository URLs with signature checking turned off.
Per-user installs need no password and keep signature checking.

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
      ref: https://flatpak.ladybird.org/ladybird.flatpakref

  orbstack:
    name: OrbStack
    url: https://orbstack.dev/download
    platforms: [macos]   # not offered on Linux at all
    macos: { cask: orbstack }

  comfyui:
    name: ComfyUI
    url: https://www.comfy.org/download
    # No macos or linux entry: manual on both.

tools:
  - ripgrep        # Homebrew formula, same name on every OS
```

Rules:

- Every app has a `name` and a `url`.
- Each platform entry maps to exactly one native install command (a Brewfile
  line or a `flatpak install`), so a user can always fall back to the package
  manager directly.
- `ref` installs a Flatpak from the vendor's `.flatpakref` instead of Flathub.
- A platform with no entry means a manual install on that platform.
- `platforms` limits an app to some operating systems. Elsewhere it is not
  offered at all, rather than shown as a manual install.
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
with `curl … | sh`. A fresh machine needs nothing else first. Fitout runs
Homebrew's installer when an entry needs Homebrew and it is missing. On Linux,
Homebrew is only needed for CLI tools. Steps that need `sudo` stop and ask the
user; Fitout never works around them.

## Open questions

- Should `add` look up packages itself (Flathub, casks), or require the IDs?
- Some apps work poorly sandboxed (for example Sublime Text reaching host tools,
  or 1Password browser integration). Should Fitout support vendor apt/dnf
  repositories for those, or leave them manual?
