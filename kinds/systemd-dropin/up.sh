#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
dir="/etc/systemd/system/$FITOUT_PARAM_UNIT.d"
file="$dir/60-fitout-$FITOUT_LAYER.conf"
if [ ! -f "$st/recorded" ]; then
  sudo test -d "$dir" || touch "$st/created-dir"
  sudo test -e "$file" && sudo cp "$file" "$st/old-file"
  touch "$st/recorded"
fi
printf '%s\n' "$FITOUT_PARAM_CONTENT" > "$st/new.conf"
if ! sudo cmp -s "$st/new.conf" "$file" 2>/dev/null; then
  fitout run -- sudo mkdir -p "$dir"
  fitout run -- sudo install -m 644 "$st/new.conf" "$file"
  fitout run -- sudo systemctl daemon-reload
fi
