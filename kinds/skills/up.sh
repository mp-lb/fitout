#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
if [ ! -f "$st/recorded" ]; then
  for d in "${skill_dirs[@]}"; do [ -e "$d" ] || echo "$d"; done > "$st/absent-dirs"
  global_skills > "$st/before"
  touch "$st/recorded"
fi
read -ra agents <<< "${FITOUT_PARAM_AGENTS:-claude-code codex}"
fitout run -- npx --yes skills add "$FITOUT_PARAM_SOURCE" --global --agent "${agents[@]}" --skill '*' --yes
global_skills | comm -13 "$st/before" - > "$st/added"
echo "Added: $(tr '\n' ' ' < "$st/added")"
