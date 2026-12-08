#!/bin/bash
conf="/etc/sysctl.d/60-fitout-$FITOUT_LAYER.conf"
while read -r key value; do
  [ -n "$key" ] || continue
  [ "$(sysctl -n "$key" 2>/dev/null)" = "$value" ] || { echo down; exit 0; }
done <<< "$FITOUT_PARAM_SET"
test -e "$conf" && echo up || echo down
