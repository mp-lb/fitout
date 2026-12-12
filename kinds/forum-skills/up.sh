#!/bin/bash
set -euo pipefail
export PATH="$HOME/.local/share/npm-global/bin:$HOME/.local/share/mise/shims:$PATH"
cd "$HOME"
st=$FITOUT_STATE
store=$FITOUT_PARAM_STORE folder=${FITOUT_PARAM_FOLDER:-/}
fm auth status >/dev/null 2>&1 || { echo "not logged in to Forum: run fm auth login, then rerun" >&2; exit 1; }
if [ ! -f "$st/recorded" ]; then
  # Where fm puts skills for each agent, and its record of installed packs.
  for d in "$HOME/.agents" "$HOME/.agents/skills" "$HOME/.codex" "$HOME/.codex/skills" \
           "$HOME/.gemini" "$HOME/.gemini/config" "$HOME/.gemini/config/skills" "$HOME/.forum/skills.json"; do
    [ -e "$d" ] || echo "$d"
  done > "$st/absent-dirs"
  if fm skills list 2>/dev/null | grep -qF "$store"; then touch "$st/was-installed"; fi
  touch "$st/recorded"
fi
fitout run -- fm skills install "$folder" --store "$store" --agents "${FITOUT_PARAM_AGENTS:-all}" --global
