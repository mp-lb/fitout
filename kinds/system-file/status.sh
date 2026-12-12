#!/bin/bash
# Up once this layer has made the copy (before that, a path already at dest is
# backed up, not adopted). The version is a hash of the copy, and "available"
# a hash of the source when they differ, so install brings the copy up to date.
set -uo pipefail
[ -f "$FITOUT_STATE/dest" ] || { echo down; exit 0; }
src="$FITOUT_MANIFEST_DIR/$FITOUT_PARAM_SRC"
dest="${FITOUT_PARAM_DEST/#\~/$HOME}"

# One line per entry: its name, type, symlink target or content and exec bit.
entry() {
  if [ -L "$1" ]; then printf 'l %s %s\n' "$2" "$(readlink "$1")"
  elif [ -d "$1" ]; then printf 'd %s\n' "$2"
  else printf 'f %s %s %s\n' "$2" "$([ -x "$1" ] && echo x || echo -)" "$(sha256sum < "$1" | cut -c 1-64)"
  fi
}
digest() {
  if [ ! -e "$1" ] && [ ! -L "$1" ]; then echo missing; return; fi
  if [ -d "$1" ] && [ ! -L "$1" ]; then
    (cd "$1" && find . -mindepth 1 -print0 | LC_ALL=C sort -z |
      while IFS= read -r -d '' f; do entry "$f" "$f"; done)
  else entry "$1" .
  fi | sha256sum | cut -c 1-8
}
readable() { [ -z "$(find "$1" ! -readable -print -quit 2>/dev/null)" ]; }

[ -e "$src" ] && readable "$src" && readable "$dest" || { echo up; exit 0; }
have=$(digest "$dest")
want=$(digest "$src")
echo "up $have"
if [ "$have" != "$want" ]; then echo "available $want"; fi
