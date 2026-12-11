# The manifest

A YAML file. Top-level fields:

- `layers:` the layers, keyed by id, in the order they're usually run.
- `inputs:` values asked once per computer and used in parameters.
- `kinds:` custom kinds, by name: a local folder or a URL pinned to a commit.
- `junk:` disposable folders that `uninstall` deletes.
- `restart: true` offers a restart after every run (see `restart` below for
  the per-layer form).

## A layer

    layers:
      signal:
        name: Signal
        kind: flatpak
        id: org.signal.Signal

`kind:` names the kind; the other keys are its parameters (`fitout docs
kinds`). Shorthand for a kind's main parameter: `signal: { flatpak:
org.signal.Signal }`.

Fields every layer can have:

| Field | Meaning |
|---|---|
| `name` | Display name |
| `url` | Where to get it by hand (required if an OS has no kind for it) |
| `needs` | Layer ids that must be up first; they come up with it |
| `tags` | Extra names for `--only` / `--skip` (a layer's kind is a tag too) |
| `default` | Ticked when first asked |
| `owns` | Paths the app writes once used: `safe` (deleted on down if new since up) and `data` (offered on uninstall) |
| `finish` | A message shown at the end of a run that brought it up |
| `restart` | `true`: a run that brings it up ends by offering a restart |
| `cleanup` | Paths down deletes if they exist |
| `linux`, `macos` | A kind and parameters for one OS |
| `platforms` | OSes the layer is offered on |
| `hardware` | Makes it a driver: offered only where a PCI device matches (below) |

## Inputs

    inputs:
      git-email: { ask: Email for git commits, default: me@example.com }
    layers:
      git-identity:
        kind: git-config
        set: user.email {git-email}

A parameter uses an input as `{id}`. Fitout asks for the inputs the run's
layers use, before changing anything, and saves the answers in
`~/.local/state/fitout/inputs.yaml`.

## Order

`needs` decides order; otherwise layers run in file order. A `user` layer
with no `needs` runs first (a download to do by hand); one with `needs` keeps
its place.

## Changing a layer

Edit a layer that's up and the next `install` replaces it: down as it was
recorded, then up as the manifest now says. Naming it in `--reinstall` does
the same, so what you took out of the layer goes too.

## Choices

The first time Fitout sees a layer it asks whether you want it, and saves the
answer. `--reselect` asks again; naming a layer in `--only` chooses it. A
`user` layer that another layer needs isn't asked about.

## Drivers

    nvidia-driver:
      name: NVIDIA graphics driver
      kind: package
      names: akmod-nvidia
      hardware: { vendor: 10de, class: "03" }

`hardware:` matches a PCI device by hex id, as `lspci -nn` shows it:
`vendor` (required), `device`, and `class` as a prefix (`"03"` is any display
controller). A driver is offered only on a computer with a matching device
(Linux), and all new drivers are asked about together, as one yes or no. A
driver that's up stays in the plan after its device is gone, so it can be
taken down.
