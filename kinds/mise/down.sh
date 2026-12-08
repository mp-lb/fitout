#!/bin/bash
# Removes what up created; layers of mise tools go down first (they need mise).
set -euo pipefail
st=$FITOUT_STATE
while read -r p; do
  if [ -n "$p" ] && { [ -e "$p" ] || [ -L "$p" ]; }; then fitout run -- rm -rf -- "$p"; fi
done < <(sort -r "$st/absent" 2>/dev/null)
fitout finish --logout "Log out and back in to drop mise from PATH."
