#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
[ "$(cat "$st/before")" = enabled ] && exit 0
old=$(cat "$st/override")
if [ -n "$old" ]; then
  fitout run -- sudo dnf config-manager setopt "$id.enabled=$old"
else
  fitout run -- sudo dnf config-manager unsetopt "$id.enabled"
fi
# The override file was made by up and holds nothing else now.
if [ ! -f "$st/override-existed" ] && [ -f "$override" ] && ! grep -q '^\[' "$override"; then
  fitout run -- sudo rm "$override"
fi
