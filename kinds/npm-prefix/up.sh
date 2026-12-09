#!/bin/bash
set -euo pipefail
export PATH="$HOME/.local/share/mise/shims:$PATH"
st=$FITOUT_STATE
prefix="$HOME/.local/share/npm-global"
cfg="${XDG_CONFIG_HOME:-$HOME/.config}"
env_file="$cfg/environment.d/npm-global.conf"
if [ ! -f "$st/recorded" ]; then
  # node-gyp caches headers when a package builds a native module.
  for p in "$prefix" "$HOME/.npm" "$HOME/.npmrc" "${XDG_CACHE_HOME:-$HOME/.cache}/node-gyp" "$cfg/environment.d" "$env_file"; do
    [ -e "$p" ] || echo "$p"
  done > "$st/absent"
  (cd "$HOME" && npm config get prefix --location=user) > "$st/old-prefix"
  touch "$st/recorded"
fi
mkdir -p "$prefix"
(cd "$HOME" && fitout run -- npm config set prefix "$prefix" --location=user)
mkdir -p "$(dirname "$env_file")"
line='PATH=${HOME}/.local/share/npm-global/bin:${PATH}'
if [ "$(cat "$env_file" 2>/dev/null)" != "$line" ]; then
  printf '%s\n' "$line" > "$env_file"
  fitout finish --logout "Restart so global npm CLIs are on PATH everywhere (a logout may not be enough)."
fi
