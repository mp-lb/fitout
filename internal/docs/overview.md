# Fitout

Fitout sets up a computer from one file, a manifest of layers. A layer is one
thing on the computer: an app, a CLI, a runtime, a setting, a file, a manual
step. Each layer has an up (bring it about) and a down (take it away).

Fitout plans before it changes anything: it works out which layers to bring
up or down, asks every question it needs, shows the plan, and asks once. Then
it runs without further questions. Every change is written to a log, and
each layer's record is kept, so down can reverse what up did.

## Basic use

    fitout install -f path/to/fitout.yaml   # choose layers, then bring them up
    fitout status                           # every layer: chosen or not, up or down
    fitout install --only <id>              # bring up one layer (and what it needs)
    fitout uninstall --only <id>            # take one layer down
    fitout uninstall                        # take every layer down
    fitout log                              # every change made, newest last

After the first `install -f`, Fitout remembers the manifest, so later
commands need no `-f`. `--dry-run` shows a plan and changes nothing. `--yes`
asks nothing (saved answers and defaults). `--verbose` prints every line of
every step. Set `FITOUT_CACHE` to a folder to keep downloads between runs.

## The admin password

If any layer needs root, Fitout asks for the admin password once, before
starting. With no terminal (an agent, a script), pass it in a file instead:

    fitout install --only <id> --yes --sudo-password-file <file>
    fitout install --only <id> --yes --sudo-password-file - < <file>   # from stdin

The password never goes into arguments, the log or `last-run/`. Every `sudo`
in the run (in kinds and `sh` layers) uses it through an askpass helper.

## Where things are

- The manifest: wherever you keep it; Fitout remembers the last one installed.
- State (`~/.local/state/fitout/`): choices (`selection.yaml`), input answers
  (`inputs.yaml`), one record folder per layer that's up (`layers/<id>/`), the
  log (`log.jsonl`), and the last run's step output (`last-run/`).

## More

    fitout docs manifest       # the manifest format
    fitout docs kinds          # every kind and its parameters
    fitout docs custom-kinds   # writing your own kind
    fitout <command> --help    # a command's flags
