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
  # dnf asks rpm to trust the repository's key at its first install from it.
  key_files this | fingerprints | while read -r fpr; do
    [ -z "$(installed_key "$fpr")" ] || echo "$fpr"
  done > "$st/keys-had"
fi
[ "$(cat "$st/before")" = enabled ] || fitout run -- sudo dnf config-manager setopt "$id.enabled=1"
