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
# Stop trusting the keys rpm took on for this repository, unless another
# enabled repository signs with them too.
shared=$(key_files others | fingerprints)
key_files this | fingerprints | sort -u | while read -r fpr; do
  grep -qxF "$fpr" "$st/keys-had" 2>/dev/null && continue
  grep -qxF "$fpr" <<< "$shared" && continue
  key=$(installed_key "$fpr")
  [ -z "$key" ] || untrust "$key"
done
