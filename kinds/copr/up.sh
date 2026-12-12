#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
if [ ! -f "$st/recorded" ]; then
  added && touch "$st/had-repo"
  # dnf asks rpm to trust the key at the first install from the repository,
  # so record it now for down.
  key=$(fitout fetch "https://download.copr.fedorainfracloud.org/results/$project/pubkey.gpg")
  fingerprint "$key" > "$st/key"
  [ -s "$st/key" ] || { echo "no signing key for $project" >&2; exit 1; }
  [ -z "$(installed_key "$(cat "$st/key")")" ] || touch "$st/had-key"
  touch "$st/recorded"
fi
[ -f "$st/had-repo" ] || added || fitout run -- sudo dnf5 copr enable -y "$project"
