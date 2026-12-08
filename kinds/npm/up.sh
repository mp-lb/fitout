#!/bin/bash
set -euo pipefail
export PATH="$HOME/.local/share/mise/shims:$PATH"
st=$FITOUT_STATE
pkg=$FITOUT_PARAM_PACKAGE
prefix="$HOME/.local/share/npm-global"
dir="$prefix/lib/node_modules/$pkg"
[ "$(cd "$HOME" && npm config get prefix)" = "$prefix" ] || { echo "npm's prefix isn't $prefix; add an npm-prefix layer to needs" >&2; exit 1; }
[ -f "$st/recorded" ] || { [ -e "$dir" ] || touch "$st/added"; touch "$st/recorded"; }
if [ -L "$dir" ]; then echo "Keeping your npm link of $pkg"; exit 0; fi
if [ ! -e "$dir" ] || [ "$FITOUT_MODE" != install ]; then
  (cd "$HOME" && fitout run -- npm install --global --no-fund --no-audit "$pkg@latest")
fi
