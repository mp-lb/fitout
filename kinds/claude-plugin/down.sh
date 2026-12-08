#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
command -v claude >/dev/null || exit 0
if [ ! -f "$st/was-installed" ] && installed; then
  fitout run -- claude plugin uninstall --scope user "$plugin"
fi
if [ -f "$st/added-marketplace" ] && has_marketplace; then
  fitout run -- claude plugin marketplace remove "$mkt"
fi
# With no plugins left, remove the traces that weren't there before.
no_plugins=$(python3 -I -c 'import json,sys
try: print("yes" if not json.load(open(sys.argv[1])).get("plugins") else "no")
except FileNotFoundError: print("yes")' "$cfg/plugins/installed_plugins.json")
if [ "$no_plugins" = yes ]; then
  while read -r t; do
    if [ -n "$t" ] && [ -e "$t" ]; then fitout run -- rm -rf -- "$t"; fi
  done < "$st/absent-traces"
  if [ -f "$st/no-enabled-key" ] && has_enabled_key; then
    # Same formatting Claude Code writes: 2-space JSON and a final newline.
    python3 -I -c 'import json,sys
p=sys.argv[1]; d=json.load(open(p))
if d.get("enabledPlugins") == {}:
    del d["enabledPlugins"]
    open(p,"w").write(json.dumps(d, indent=2)+"\n")' "$cfg/settings.json"
    echo "Removed the empty enabledPlugins from $cfg/settings.json"
  fi
fi
