#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
[ -f "$st/dest" ] || exit 0
dest=$(cat "$st/dest")
if [ -e "$dest" ] || [ -L "$dest" ]; then fitout run -- sudo rm -rf -- "$dest"; fi
if [ -e "$st/backup" ] || [ -L "$st/backup" ]; then fitout run -- sudo cp -a "$st/backup" "$dest"; fi
while read -r d; do   # deepest first
  if [ -n "$d" ] && [ -d "$d" ] && [ -z "$(ls -A "$d")" ]; then fitout run -- sudo rmdir -- "$d"; fi
done < "$st/created-dirs"
