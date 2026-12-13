# Fitout spec

Status: draft for v1. Replaces the 0.2 spec (apps and Homebrew tools,
install only).

## Problem

Setting up a computer means installing apps, tools and runtimes from
several sources, changing settings and running custom steps. Each step is easy
alone. Together they become a script nobody can reverse, re-run safely or
read: dependencies get hand-sorted into blocks, the admin password is asked at
random points, and nothing records what changed.

## Goals

- **One manifest** declares everything a computer should have, readable and
  editable by a person or an agent.
- **Everything goes back.** Every change Fitout makes can be undone, back to
  the computer as it was, almost byte for byte.
- **Plan, then execute.** Every question comes first; then it runs unattended.
- **Agents manage the computer through the CLI,** so the manifest never drifts
  from reality, and Fitout itself tells them the rules (`fitout how-to`).
- **Package managers do the hard parts.** Fitout owns the experience: the
  graph, the plan, the records, the log.

## Non-goals

- Fitout's core never downloads, unpacks or builds software. Kinds may (an
  `rpm` from a GitHub release, an AppImage), but only under the rules below:
  verified, recorded, reversible.
- Opinions about shells, themes or dotfiles. A manifest can manage them with
  script layers; Fitout ships no defaults.
- Fleet management (MDM). Windows, for now.

## The model

**A layer is one thing on the computer,** with an up and a down: an app, a
tool, a runtime, a setting, a custom step. There is one level: Pinta and
`node` are equals.

**A kind says how a layer goes up and down.** Fitout ships built-in kinds; a
manifest can add custom kinds as scripts. Layers are instances of a kind with
parameters.

**Only `needs:` orders.** Each layer lists what it directly needs. Fitout sorts
the graph: up in dependency order, down in reverse; a cycle is an error.
Tags group layers for choosing and filtering, never for
order.

**One thing per layer.** Three apps installed the same way are three layers.
Fitout batches same-kind layers into one transaction when it runs (one
`flatpak install`, one dnf transaction) and still records and logs per layer.

## Manifest

```yaml
kinds:
  github-rpm: https://raw.githubusercontent.com/me/kinds/3f9c2e1/github-rpm/
  zsh-setup:  ./kinds/zsh                    # local path, while developing

layers:
  signal:
    name: Signal
    linux: { flatpak: org.signal.Signal }
    platforms: [linux]
  obs-studio:
    name: OBS Studio
    macos: { cask: obs }
    linux: { flatpak: com.obsproject.Studio }
  forum:
    name: Forum
    url: https://forumlabs.net/
    linux:
      kind: github-rpm
      repo: mp-lb/releases
      tag: forum-desktop-v*
      asset: forum-linux-x86_64.rpm
    cleanup: [~/.config/Forum]
  comfyui-download:
    kind: user
    msg: Download the Linux AppImage from https://www.comfy.org/download
    check: ls ~/Downloads/comfyui-desktop-*.AppImage
  comfyui:
    kind: appimage
    from: ~/Downloads/comfyui-desktop-*.AppImage
    needs: [comfyui-download]
  mise:      { kind: mise }
  node:      { mise: node@lts, needs: [mise], default: yes }
  forum-cli: { npm: "@mp-lb/forum-cli", needs: [node], tags: [work] }
  show-desktop:
    gsettings: org.gnome.desktop.wm.keybindings show-desktop "['<Super>d']"
  zsh: { kind: zsh-setup, needs: [mise] }

junk:
  - ~/scratch
```

Rules:

- **One list.** `layers:` holds every layer; keep related ones next to each
  other (a download beside its app). A 0.2 `apps:` section is still read, and
  its layers get the tag `apps`.
- **Tags:** a layer's own `tags:` plus the names of its kinds, so
  `--only flatpak` and `--only work` both work.
- **A layer's kind:** `kind:` with flat parameters, or the shorthand
  `<built-in kind>: <main parameter>` (`flatpak: org.signal.Signal`). The 0.2
  format is this shorthand, so 0.2 manifests stay valid.
- **Per OS:** `linux:` and `macos:` each hold a kind and its parameters. A
  layer with no entry for this OS is a manual install there (its `url`);
  `platforms:` limits a layer to some OSes so it isn't offered elsewhere.
- **Common fields:** `name`, `url` (required when there's no kind for an OS
  the layer is used on, so it can be installed by hand there), `needs`, `tags`, `default` (pre-ticked when first asked; only with a good reason),
  `cleanup` (paths down deletes if they exist), `restart` (needs a restart once up).
- **`kinds:`** maps a name to a custom kind: a URL pinned to a commit (or with
  `sha256:`), or a local path. A branch URL is refused.
- **`inputs:`** are values that belong to the person or computer, not the
  manifest: a device name, the name and email for git commits. Each has
  `ask:` (the question) and an optional `default:`. A layer uses one in any
  parameter as `{id}`. Fitout asks for the inputs the run's layers use, with
  the other questions before anything changes, and saves the answers per
  computer (`~/.local/state/fitout/inputs.yaml`), so it asks once. `--yes`
  uses saved answers and stops if one is missing. To change an answer, edit
  that file.

  ```yaml
  inputs:
    device-name: { ask: Device name }
    git-email:   { ask: Email for git commits }
  layers:
    device-name: { kind: hostname, hostname: "{device-name}" }
  ```
- **Restarts:** a step that needs a restart says so, and a successful run
  ends by offering one (default yes; with `--yes` or no terminal it only
  says to). A kind calls `fitout finish --restart` when it changed something
  that needs it (a PATH change, a new login shell); a layer can say
  `restart: true`. A run where no such step ran doesn't offer one. A
  top-level `restart: true` offers it after every run (rarely wanted).
- **Drivers:** `hardware:` makes a layer a driver, offered only on a
  computer with a matching PCI device: `vendor` (required), `device` and
  `class` (a prefix, so `"03"` is any display controller), as hex ids the
  way `lspci -nn` shows them. Fitout reads them from `/sys/bus/pci/devices`,
  so on macOS no driver is offered. A driver that's up stays in the plan
  after its device is gone, so it can still be taken down.

  ```yaml
  nvidia-driver:
    name: NVIDIA graphics driver
    kind: package
    names: akmod-nvidia
    needs: [nvidia-repo]
    hardware: { vendor: 10de, class: "03" }
  ```
- **`junk:`** lists disposable folders that `uninstall` deletes. Fitout refuses
  `~` itself, `~/.claude` and anything under it.
- The 0.2 list form of `tools:` (Homebrew formulae) is still read: each entry
  becomes a `brew` layer on macOS. On Linux Fitout says how to move it to mise.

## Kinds

Built in, for v1:

| Kind | Up | Down | Root |
|---|---|---|---|
| `flatpak` | `flatpak install --user` (Flathub, or `ref:` a vendor `.flatpakref`) | `uninstall --user`, plus the remote if Fitout added it and nothing uses it | no |
| `cask`, `brew` | `brew install` (macOS) | `brew uninstall` | no |
| `mise` | the mise binary, checksum-verified | removes it and its data | no |
| `mise` tools (`mise: node@lts`) | `mise use --global` | restore the previous default, uninstall versions it added | no |
| `npm` | `npm install --global` into a user prefix | `npm uninstall --global` | no |
| `user` | show `msg`, wait for done; skip if `check` passes. With no `needs` it runs first; with `needs` it keeps its manifest position, so a login placed last ends the run | show the optional undo message | no |
| `sh` (inline: any layer with `up:`) | run `up`; skip if `check` passes | run the `down` recorded at up | if `root: yes` |
| `script` | a one-off `up.sh` / `down.sh` (a custom kind used once) | | as declared |

Later: `dnf` and `rpm` (with vendor repos and keys), `appimage`, `gsettings`,
GNOME extensions, `prune`. Each OS's package manager sits behind a backend
(Fedora dnf, Debian apt, Arch pacman, macOS Homebrew); the core never names a
distro.

A **custom kind** is a folder:

```
github-rpm/
  kind.yaml     params, requires, root
  up.sh
  down.sh
  status.sh     optional: prints "up <version>" or "down", and "available <version>"
```

```yaml
# kind.yaml
params:
  repo:  { required: true }
  tag:   { required: true }
  asset: { required: true }
requires: [dnf]        # commands that must exist when it runs
root: true             # Fitout unlocks sudo before the run
```

- Fitout runs the scripts once per layer with `FITOUT_LAYER`, `FITOUT_STATE`
  (the layer's state folder), `FITOUT_MODE` (`install`, `update`, `reinstall`)
  and one `FITOUT_PARAM_<NAME>` per parameter.
- Scripts never ask questions. Fitout asks everything during planning and
  passes the answers in.
- Every change a script makes goes through `fitout run -- <command>`, which
  runs it and writes the log line.
- A step only the user can take once the run is over (restart an app) goes
  through `fitout finish [--restart] <message>`; `--restart` when the step
  needs a restart of the computer. `FITOUT_MANIFEST_DIR`
  is the manifest's folder, for files a layer refers to.
- When a layer goes up, Fitout copies the kind's files into the layer's state
  folder. Down always runs that copy, so it matches what was done even if the
  kind has changed or gone.
- `needs:` in `kind.yaml` lists kinds this kind builds on. Every layer of
  the kind then needs the manifest's layers of those kinds, so
  `gh: { kind: mise-tool, tool: gh@latest }` needs the `mise` layer without
  saying so. With no such layer, planning stops and says what to add. Needs
  on one particular layer (`npm-prefix` needs the `node` layer) go in the
  manifest.
- `requires:` is checked just before the layer runs, not while planning: on a
  fresh computer an earlier layer may be what installs it. A failed check names
  what's missing ("forum-cli (npm): no node").

## Running

```bash
fitout install                    # bring up everything chosen ("apply" is an alias)
fitout install --only apps        # by id or tag; also brings up what they need
fitout install --skip personal    # also skips what needs them
fitout uninstall --only zsh       # zsh, after whatever needs it
fitout install --dry-run          # show the plan, change nothing
```

1. **Plan.** Load the manifest, pick this OS's entries, and ask every
   question:
   - which layers (first run: all; later: only new ones), with dependencies
     ticked automatically ("node, needed by forum-cli"). Space ticks one,
     ctrl+a ticks or unticks all, / filters. Only `default: yes` layers start
     ticked. A `user` step that another layer needs (a download, a login) is
     never asked about: what needs it brings it in. A layer named by id in
     `--only` counts as chosen. The plan names the layers this computer
     declined, so a left-out app doesn't go unnoticed
   - drivers this computer's hardware needs, as one question listing them
     ("Install the drivers this computer needs? [Y/n]"), asked before the
     picker: nobody picks drivers one by one. The answer is saved like any
     other choice, so a new driver in the manifest is asked about again
   - update, reinstall or skip for layers already up (newer: update, default
     yes; same version: reinstall, default no)
   - replace for a layer already up whose kind or parameters changed in the
     manifest since (inputs filled with saved answers): down from its record,
     then up as the manifest now says, also when `--reinstall` names it. A
     one-way layer is run again instead; a manual (`user`) layer isn't
     replaced for an edited message.
   - on uninstall: whether to delete app data found since up (default no)
   Then sort the graph and work out whether any layer needs root.
2. **Show the plan,** with manual steps (`user` layers, apps with no method
   here) first, so they can be done while the rest runs. Confirm once.
3. **Execute** with no further questions. In a terminal, the running step's
   header stays pinned with a timer and its last few output lines in a dim
   colour; each finished step collapses to one line (`✓ up voxtype  [3/15]
   12s`), and a failed one keeps its last lines and the error. Each step's
   full output is saved in the state folder's `last-run/`. `--verbose`, or no
   terminal, prints every line. Manual steps always print plainly. If any layer needs root, ask for
   the admin password once at the start and keep sudo unlocked until the run
   ends. With no terminal, `--sudo-password-file <file>` (`-` for stdin) gives
   the password instead: Fitout checks it with `sudo -S -v`, then puts a
   `sudo` shim first on PATH that runs the real sudo with an askpass helper,
   since without a terminal sudo's ticket covers only one parent process. The
   password is kept in a private file deleted when the run ends, never in
   arguments, the environment, the log or an error. A failed layer stops the layers that need it, not unrelated ones.
4. **Finish.** Show each end-of-run message once, under "To finish:": from
   `fitout finish` in kinds, and from a layer's `finish:` field when it came
   up. If the run succeeded and a step that ran asked for a restart, offer
   to restart as the very last step, since it ends the session. A `user` layer is for something needed mid-run (a
   download a later layer installs); `finish` is for after.

**Flags:** `--dry-run` shows the plan and stops. `--yes` uses saved answers
and defaults, never deletes app data, and fails at once if root is needed and
sudo can't be unlocked without a prompt (or `--sudo-password-file`). With no terminal, anything that would
ask stops before any change, with a message saying which flag to use.

## Records and log

```
~/.local/state/fitout/
  selection.yaml        layers chosen and declined on this computer
  layers/<id>/          exists while the layer is up
    kind/               copy of the custom kind that ran up
    ...                 the kind's own records
  log.jsonl             append-only history
```

**A layer's state folder is the contract.** Up creates it and records what it
will change (and old values) before changing anything. Down reads it, reverses
exactly that, and deletes the folder last. Nothing else touches it.

**The log is history,** never read by logic:

```json
{"time":"2026-12-09T01:12:03+07:00","run":"r-7f3a","layer":"signal","action":"up","step":"flatpak install --user flathub org.signal.Signal","result":"ok"}
```

Built-in and custom kinds write the same lines. Dry runs and cancelled plans
are logged as `planned` and `cancelled`. Read it with
`fitout log [--layer ID] [--since DATE]`.

## The layer contract

Every kind, built-in or custom, follows these rules. `fitout how-to` explains
each one with examples.

1. **Record before changing,** so a half-finished up can be undone.
2. **Down reverses exactly what up recorded** and touches nothing else.
3. **All install data counts:** files a package's own scripts create, folders
   it doesn't own, groups, alternatives, keys, caches, temp files. Runtime
   data (what an app writes once used) is declared in `owns` (see "What down
   removes").
4. **Idempotent in every state:** up when up, down when down, and a rerun
   after an interrupted run all do the right thing, checking the computer, not
   the last run's progress.
5. **Packages recorded by name;** "added" means not installed at all before,
   so updates are covered and pre-existing packages are never removed.
6. **Verify downloads** with the vendor's key (in a throwaway keyring) or the
   publisher's checksum. Refuse anything unverified.
7. **Proved by snapshot:** `fitout snapshot before`, up, down without
   launching the app, `fitout snapshot after`; the diff must be empty apart
   from `data` paths and undeclared runtime files.

## What down removes

Down can't promise to remove everything an app ever wrote: apps write where
they like, more over time, and some of it is yours. So the promise comes in
tiers, and Fitout provides the primitives; how thorough a kind is stays its
author's choice.

| Tier | What | Down |
|---|---|---|
| Recorded | Everything the step changes itself: files, packages, settings (with old values), services, groups, repos, keys | Reversed exactly. Guaranteed. |
| Owned, `safe` | Paths the tool makes that it can make again: caches, downloaded versions, build output | Deleted if they didn't exist before up |
| Owned, `data` | Paths that may hold something you made or configured: history, settings changed in the app, logins, projects | Never deleted automatically; offered in one question at the end of an uninstall (default no) |
| Undeclared | Anything else the app writes | Left alone |
| One-way | Steps whose undo costs more than it's worth (removing preinstalled apps) | Not undone. Fitout says so in the plan before install; uninstall skips the step and prints how to undo it by hand. |

A kind declares owned paths in `kind.yaml`, and a layer in the manifest (for
generic kinds like `mise-tool`, where the paths depend on the tool); the two
lists add up. A path may use `{param}` for a layer parameter. Fitout's core
records which existed before the first up, and on down deletes the `safe`
ones that are new, read-only trees included:

```yaml
# kind.yaml
owns:
  safe: [~/.cache/mise, ~/.local/share/mise/installs]
  data: [~/.config/mise]
one-way: false

# fitout.yaml
gh:
  kind: mise-tool
  tool: gh@latest
  owns:
    safe: [~/.cache/gh, ~/.local/state/gh]
    data: [~/.config/gh]
```

A one-way kind's up may write `undo.txt` in its state folder: a command or
sentence saying how to undo it by hand, which uninstall prints. The data
question comes once per uninstall, listing each layer's new `data` paths;
for kinds that declare no owned paths, it falls back to new entries in the
usual app-data folders named after the layer's id or package.

Two rules keep down reliable. **It's rerunnable:** "already gone" is
success, so an interrupted uninstall is finished by running it again.
**Downs run in reverse order of needs:** a tool goes down before what it
needs, and if a step fails, what it needs stays up.

### Finding the owned paths

Two sources, used together:

1. **Conventions: known without running anything.** Where tools of this sort
   keep things by rule or habit, derived from the tool's name and docs:
   - the XDG folders: `~/.config/<name>`, `~/.cache/<name>`,
     `~/.local/share/<name>`, `~/.local/state/<name>`;
   - a dot-folder or dot-file in home: `~/.<name>`, `~/.<name>rc`;
   - system places: `/etc/<name>`, `/opt/<name>`, `/var/lib/<name>`,
     `/usr/local/<name>`;
   - the platform's own: `~/.var/app/<id>` for a Flatpak,
     `~/Library/Application Support/<name>` and `~/Library/Caches/<name>` on
     macOS;
   - where the tool says, asked directly: `go env GOCACHE GOMODCACHE`,
     `npm config get cache`, `mise doctor`, and the environment variables its
     docs name (`MISE_DATA_DIR`, `CARGO_HOME`).
2. **Discovery: found by watching it.** Take a wide snapshot, bring the step
   up, use the tool the normal way (install a version, run a command, open
   the app), bring it down, snapshot again. The wide snapshot lists every
   path whose name matches the tool (case ignored, anywhere on the system)
   plus a deep listing of where setups write (`/etc`, `/opt`, `/usr/local`,
   `/var/lib`, home's config, data, state and cache folders). What's still
   there after down is a candidate, wherever it lives and whatever it's
   called: discovery finds what conventions miss (a dependency like `runc`, a
   folder like `/etc/cni`, a tool's telemetry under someone else's name).

Then label each candidate: `safe` if the tool can make it again, `data` if
it could hold something you made or configured; when unsure, `data`. Prove
it: after down, the wide snapshot's diff is empty apart from `data` paths.

## Commands

| Command | Does |
|---|---|
| `install` (`apply`) | Bring up chosen layers |
| `uninstall` | Take layers down, then delete `junk:` |
| `add <id> …` | Add a layer to the manifest and bring it up |
| `remove <id>` | Take a layer down and remove it from the manifest |
| `status` | Every layer: chosen, up or down, version, update available |
| `log` | The history |
| `run -- <cmd>` | For custom kinds: run one change and log it |
| `fetch URL [--sha256 SUM]` | For custom kinds: download once into `FITOUT_CACHE` (a temporary folder per run unless set) and print the local path |
| `finish [--restart] [msg]` | For custom kinds: a message for the end of the run, or a restart request |
| `snapshot NAME` | Record what layers can touch, for proving a layer |
| `kind show NAME` | Print a custom kind's files and pin |
| `docs [topic]` | Built-in docs: what Fitout does and how to use it (`manifest`, `kinds`, `custom-kinds`); kinds are described from their `kind.yaml` |

The manifest is `--file` / `FITOUT_FILE`, else the one this computer last
installed from (Fitout remembers it in its state folder, `manifest-path`),
else `~/.config/fitout/fitout.yaml`. So after the first `fitout install -f
PATH`, every command works from any folder with no `--file`.

`add` and `remove` edit only the layer's own lines (and, for `remove`, a
comment directly above it): the rest of the manifest stays byte for byte the
same, blank lines, comments and spacing included.

## v1 scope

1. Core: layers, kinds, graph, plan, records, log; the manifest with 0.2
   compatibility.
2. Kinds: `flatpak` (with down), `user`, `script` and custom kinds (local and
   URL).
3. Commands: `install` / `uninstall` with `--only`, `--skip`, `--dry-run`,
   `--yes`; `status`; `log`.
4. Proof: computer-setup's script layers rebuilt as custom kinds, passing the
   snapshot benchmark.
5. Then: `mise`, `npm`, `cask`/`brew` with down, `snapshot`, the built-in docs,
   `add`/`remove`.

## Open questions

- **Abstract dependencies:** should a kind be able to require "a layer of kind
  X" so Fitout adds `needs:` itself, instead of a `requires:` check plus a
  hand-written `needs:`? Start without; add it if hand-written `needs:` gets
  tedious.
- **Implicit backends:** should Fitout add `mise` or the Flathub remote as
  layers on its own when something needs them (visible in the plan,
  removable), or require them in the manifest?
- **Batching custom kinds:** a `batch.sh` entry point taking several layers,
  so a custom `rpm` kind can still run one dnf transaction?
- **`add` lookups:** should `add` search Flathub and casks itself, or require
  ids?
