#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
src="$FITOUT_MANIFEST_DIR/$FITOUT_PARAM_SRC"
dest="${FITOUT_PARAM_DEST/#\~/$HOME}"
[ -e "$src" ] || { echo "$src does not exist" >&2; exit 1; }

# Record first, once: the destination, what was there, folders to create.
if [ ! -f "$st/dest" ]; then
  if [ -e "$dest" ] || [ -L "$dest" ]; then cp -a "$dest" "$st/backup"; fi
  d=$(dirname "$dest")
  while [ ! -e "$d" ]; do echo "$d"; d=$(dirname "$d"); done > "$st/created-dirs"
  echo "$dest" > "$st/dest"
fi
mkdir -p "$(dirname "$dest")"
if [ -e "$dest" ] || [ -L "$dest" ]; then fitout run -- rm -rf -- "$dest"; fi
fitout run -- cp -a "$src" "$dest"
