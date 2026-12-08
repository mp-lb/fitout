#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
mkdir -p "$st/old"
[ -f "$st/recorded" ] || { [ -e "$HOME/.gitconfig" ] || touch "$st/created-gitconfig"; touch "$st/recorded"; }
while read -r key value; do
  [ -n "$key" ] || continue
  if [ ! -e "$st/old/$key" ]; then
    git config --global --get "$key" > "$st/old/$key" || echo "@unset" > "$st/old/$key"
  fi
  fitout run -- git config --global "$key" "$value"
done <<< "$FITOUT_PARAM_SET"
