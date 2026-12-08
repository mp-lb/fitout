#!/bin/bash
set -euo pipefail
export PATH="$HOME/.local/share/mise/shims:$PATH"
st=$FITOUT_STATE
if ! grep -qx "$HOME/.npmrc" "$st/absent" && command -v npm >/dev/null; then
  (cd "$HOME" && fitout run -- npm config set prefix "$(cat "$st/old-prefix")" --location=user)
fi
while read -r p; do
  if [ -n "$p" ] && [ -e "$p" ]; then fitout run -- rm -rf -- "$p"; fi
done < <(sort -r "$st/absent")
