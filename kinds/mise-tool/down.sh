#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
[ -x "$mise" ] || exit 0   # mise already gone, and its tools with it
prev=$(cat "$st/previous-default" 2>/dev/null || true)
if [ -n "$prev" ]; then
  fitout run -- "$mise" use --global --yes "$key@$prev"
else
  fitout run -- "$mise" unuse --global --no-prune "$key" || true
fi
while read -r v; do
  [ -n "$v" ] || continue
  grep -qxF "$v" "$st/installed-before" 2>/dev/null || fitout run -- "$mise" uninstall "$key@$v" || true
done < <(installed_versions)
