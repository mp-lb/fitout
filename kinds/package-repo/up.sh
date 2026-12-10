#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
status=$(repo_status)
if [ -z "$status" ]; then
  echo "dnf has no repository $id: install the package that defines it first" >&2
  exit 1
fi
if [ ! -f "$st/before" ]; then
  echo "$status" > "$st/before"
  override_value > "$st/override"
  [ -f "$override" ] && touch "$st/override-existed"
fi
[ "$(cat "$st/before")" = enabled ] || fitout run -- sudo dnf config-manager setopt "$id.enabled=1"
