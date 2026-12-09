#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
[ -f "$st/old-name" ] || exit 0
old=$(cat "$st/old-name")
if [ "$(hostnamectl hostname --static 2>/dev/null)" != "$old" ]; then
  fitout run -- sudo hostnamectl set-hostname "$old"
fi
