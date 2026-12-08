#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
names=$FITOUT_PARAM_NAMES
[ -f "$st/added" ] || for n in $names; do rpm -q "$n" >/dev/null 2>&1 || echo "$n"; done > "$st/added"
if [ "$FITOUT_MODE" = reinstall ]; then
  fitout run -- sudo dnf reinstall -y $names
else
  fitout run -- sudo dnf install -y $names
fi
