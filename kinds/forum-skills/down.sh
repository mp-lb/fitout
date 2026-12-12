#!/bin/bash
set -euo pipefail
export PATH="$HOME/.local/share/npm-global/bin:$HOME/.local/share/mise/shims:$PATH"
cd "$HOME"
st=$FITOUT_STATE
store=$FITOUT_PARAM_STORE folder=${FITOUT_PARAM_FOLDER:-/}
[ -f "$st/was-installed" ] && exit 0
if command -v fm >/dev/null; then
  fitout run -- fm skills uninstall "$folder" --store "$store" --global
fi
# fm's record, once it lists no packs ("sets" in its version 1 format).
rec="$HOME/.forum/skills.json"
if grep -qxF "$rec" "$st/absent-dirs" && [ -f "$rec" ] &&
   python3 -I -c 'import json,sys; m=json.load(open(sys.argv[1])); sys.exit(0 if not (m.get("packs") or m.get("sets")) else 1)' "$rec"; then
  fitout run -- rm -f "$rec"
fi
while read -r d; do
  if [ -n "$d" ] && [ -d "$d" ] && [ -z "$(ls -A "$d")" ]; then fitout run -- rmdir -- "$d"; fi
done < <(sort -r "$st/absent-dirs")
