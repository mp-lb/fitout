#!/bin/bash
set -euo pipefail
export PATH="$HOME/.local/share/mise/shims:$PATH"
st=$FITOUT_STATE
pkg=$FITOUT_PARAM_PACKAGE
dir="$HOME/.local/share/npm-global/lib/node_modules/$pkg"
[ -f "$st/added" ] || exit 0
if [ -L "$dir" ]; then echo "Leaving your npm link of $pkg"; exit 0; fi
if [ -e "$dir" ] && command -v npm >/dev/null; then
  (cd "$HOME" && fitout run -- npm uninstall --global --no-fund --no-audit "$pkg")
fi
