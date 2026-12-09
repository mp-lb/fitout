#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
# Record first, once: the old static name (empty if none was set).
[ -f "$st/recorded" ] || { hostnamectl hostname --static > "$st/old-name" 2>/dev/null || true; touch "$st/recorded"; }
if [ "$(hostnamectl hostname --static 2>/dev/null)" != "$FITOUT_PARAM_HOSTNAME" ]; then
  fitout run -- sudo hostnamectl set-hostname "$FITOUT_PARAM_HOSTNAME"
fi
