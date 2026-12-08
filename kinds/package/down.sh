#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
mapfile -t remove < <(while read -r n; do [ -n "$n" ] && rpm -q "$n" >/dev/null 2>&1 && echo "$n"; done < "$st/added")
if [ ${#remove[@]} -gt 0 ]; then fitout run -- sudo dnf remove -y "${remove[@]}"; fi
