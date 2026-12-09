#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
for f in "$st"/old/*; do
  [ -f "$f" ] || continue
  key=$(basename "$f")
  if [ "$(cat "$f")" = "@unset" ]; then
    fitout run -- git config --global --unset-all "$key" || true
  else
    fitout run -- git config --global "$key" "$(cat "$f")"
  fi
done
# git leaves empty section headers behind; drop the file if it holds nothing else.
# Shared with other steps: an empty file is the same as none, whoever made it.
if [ -f "$HOME/.gitconfig" ] && [ -z "$(git config --global --list 2>/dev/null)" ]; then
  fitout run -- rm -f "$HOME/.gitconfig"
fi
