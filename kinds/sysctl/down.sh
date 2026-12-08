#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
conf="/etc/sysctl.d/60-fitout-$FITOUT_LAYER.conf"
if [ -f "$st/old-conf" ]; then
  fitout run -- sudo install -m 644 "$st/old-conf" "$conf"
elif sudo test -e "$conf"; then
  fitout run -- sudo rm -f "$conf"
fi
while read -r key value; do
  [ -n "$key" ] && fitout run -- sudo sysctl -q -w "$key=$value"
done < "$st/old-values"
