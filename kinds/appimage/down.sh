#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
while read -r p; do
  if [ -e "$p" ]; then fitout run -- rm -rf -- "$p"; fi
done < <(cat "$st/paths" 2>/dev/null)
# Folders up created, only if nothing else is in them now.
while read -r d; do
  if [ -d "$d" ] && [ -z "$(ls -A "$d")" ]; then fitout run -- rmdir -- "$d"; fi
done < <(cat "$st/absent-dirs" 2>/dev/null)
