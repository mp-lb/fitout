#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
[ -f "$st/had-repo" ] || ! added || fitout run -- sudo dnf5 copr remove -y "$project"
if [ ! -f "$st/had-key" ] && [ -s "$st/key" ]; then
  key=$(installed_key "$(cat "$st/key")")
  [ -z "$key" ] || untrust "$key"
fi
