# Custom kinds

A kind is a folder:

    my-kind/
      kind.yaml   # parameters and requirements
      up.sh       # bring a layer up
      down.sh     # take it down
      status.sh   # optional: print "up" or "down"

Use it from a manifest with `kinds: { my-kind: ./kinds/my-kind }`, then
`kind: my-kind` in a layer.

## kind.yaml

    # What the kind does (shown by `fitout docs kinds`).
    params:
      name: { required: true }   # one line each
      size: { default: "10" }
    requires: [curl]        # commands that must exist
    platforms: [linux]      # OSes it works on
    root: true              # it uses sudo (Fitout asks for the password once)
    needs: [mise]           # kinds this builds on: each layer of this kind
                            # needs the manifest's layers of those kinds
    files: [lib.sh]         # extra files the scripts use
    owns:
      safe: [~/.cache/my-tool]   # paths the tool writes; {param} allowed
      data: [~/.config/my-tool]
    one-way: false          # true: down doesn't undo it

## The scripts

Fitout runs them with:

| Variable | Value |
|---|---|
| `FITOUT_LAYER` | the layer id |
| `FITOUT_STATE` | the layer's own folder, for records |
| `FITOUT_MODE` | `install`, `update` or `reinstall` |
| `FITOUT_MANIFEST_DIR` | the manifest's folder |
| `FITOUT_PARAM_<NAME>` | each parameter, upper case, `-` as `_` |

- Change things through `fitout run -- <command>`, which runs it and logs it.
- Download with `fitout fetch <url> [--sha256 <sum>]`, which prints the path
  of a local copy (see below).
- `fitout finish "<message>"` shows a message at the end of the run;
  `fitout finish --restart` asks for a restart.
- Scripts never ask questions.
- Call plain `sudo` (found on PATH), never `/usr/bin/sudo`: with
  `--sudo-password-file`, Fitout puts its own `sudo` first on PATH.
- When a layer comes up, Fitout copies the kind's files into its record, and
  down runs that copy.

A layer's down undoes its up from what up recorded in `FITOUT_STATE`: write
down what exists before changing it. Down may run again after stopping
halfway, so "already gone" counts as done.

## Downloads

`fitout fetch` keeps each file in `FITOUT_CACHE`, keyed by its sha256 (and
checked) or, without `--sha256`, by its URL. During a run `FITOUT_CACHE` is a
temporary folder deleted at the end. Set it yourself to keep the files:
later runs, and other computers that share the folder, download nothing again.
