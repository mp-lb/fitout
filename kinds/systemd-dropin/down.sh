#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
dir="/etc/systemd/system/$FITOUT_PARAM_UNIT.d"
file="$dir/60-fitout-$FITOUT_LAYER.conf"
if [ -f "$st/old-file" ]; then
  fitout run -- sudo install -m 644 "$st/old-file" "$file"
elif sudo test -e "$file"; then
  fitout run -- sudo rm -f "$file"
fi
if [ -f "$st/created-dir" ] && sudo test -d "$dir" && [ -z "$(sudo ls -A "$dir")" ]; then
  fitout run -- sudo rmdir "$dir"
fi
fitout run -- sudo systemctl daemon-reload
