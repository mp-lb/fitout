#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
mapfile -t names < <(grep . "$st/added" 2>/dev/null || true)
if [ ${#names[@]} -gt 0 ] && command -v npx >/dev/null; then
  fitout run -- npx --yes skills remove --global --yes "${names[@]}"
fi
# Folders the skills CLI made, deepest first, once empty (it may leave a lock file).
while read -r d; do
  [ -n "$d" ] && [ -d "$d" ] || continue
  if [ "$(ls -A "$d")" = .skill-lock.json ]; then fitout run -- rm -f "$d/.skill-lock.json"; fi
  if [ -z "$(ls -A "$d")" ]; then fitout run -- rmdir -- "$d"; fi
done < <(sort -r "$st/absent-dirs")
true
