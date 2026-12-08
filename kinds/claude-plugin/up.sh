#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
if [ ! -f "$st/recorded" ]; then
  installed && touch "$st/was-installed"
  has_marketplace || touch "$st/added-marketplace"
  # Claude Code leaves these behind after the last plugin is uninstalled.
  for t in "${traces[@]}"; do [ -e "$t" ] || echo "$t"; done > "$st/absent-traces"
  has_enabled_key || touch "$st/no-enabled-key"
  touch "$st/recorded"
fi
if ! has_marketplace; then
  [ -n "${FITOUT_PARAM_MARKETPLACE:-}" ] || { echo "no marketplace $mkt; set marketplace: to its source" >&2; exit 1; }
  fitout run -- claude plugin marketplace add "$FITOUT_PARAM_MARKETPLACE"
fi
installed || fitout run -- claude plugin install --scope user "$plugin"
