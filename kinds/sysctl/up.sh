#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
conf="/etc/sysctl.d/60-fitout-$FITOUT_LAYER.conf"
if [ ! -f "$st/recorded" ]; then
  while read -r key value; do
    [ -n "$key" ] && printf '%s %s\n' "$key" "$(sysctl -n "$key")"
  done <<< "$FITOUT_PARAM_SET" > "$st/old-values"
  [ -e "$conf" ] && sudo cp "$conf" "$st/old-conf"
  touch "$st/recorded"
fi
content=$(while read -r key value; do [ -n "$key" ] && printf '%s = %s\n' "$key" "$value"; done <<< "$FITOUT_PARAM_SET")
if [ "$(sudo cat "$conf" 2>/dev/null)" != "$content" ]; then
  printf '%s\n' "$content" > "$st/new.conf"
  fitout run -- sudo install -m 644 "$st/new.conf" "$conf"
fi
fitout run -- sudo sysctl --load "$conf"
