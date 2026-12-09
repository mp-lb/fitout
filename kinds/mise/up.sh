#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
bin="$HOME/.local/bin/mise"
cfg="${XDG_CONFIG_HOME:-$HOME/.config}"
env_file="$cfg/environment.d/mise.conf"
paths=("$bin" "$cfg/mise" "${XDG_DATA_HOME:-$HOME/.local/share}/mise" "${XDG_CACHE_HOME:-$HOME/.cache}/mise"
       "${XDG_STATE_HOME:-$HOME/.local/state}/mise" "$cfg/environment.d" "$env_file"
       "${XDG_CACHE_HOME:-$HOME/.cache}/sigstore-rust")   # mise verifies downloads with sigstore
# Record first, once: everything mise creates that didn't exist.
[ -f "$st/absent" ] || for p in "${paths[@]}"; do [ -e "$p" ] || [ -L "$p" ] || echo "$p"; done > "$st/absent"

if [ ! -x "$bin" ] || [ "$FITOUT_MODE" != install ]; then
  read -r tag url sha < <(curl -fsSL https://api.github.com/repos/jdx/mise/releases/latest | python3 -I -c '
import json, sys
r = json.load(sys.stdin)
a = next(a for a in r["assets"] if a["name"] == "mise-%s-linux-x64" % r["tag_name"])
print(r["tag_name"], a["browser_download_url"], a["digest"].removeprefix("sha256:"))')
  tmp=$(mktemp)
  trap 'rm -f "$tmp"' EXIT
  curl -fsSL -o "$tmp" "$url"
  [ "$(sha256sum < "$tmp" | cut -d ' ' -f 1)" = "$sha" ] || { echo "mise $tag: checksum does not match GitHub's" >&2; exit 1; }
  mkdir -p "$(dirname "$bin")"
  fitout run -- install -m 755 "$tmp" "$bin"
  echo "mise $tag (sha256 checked)."
fi

# Shims on PATH for every login session, terminals and GUI apps alike.
mkdir -p "$(dirname "$env_file")"
line='PATH=${HOME}/.local/share/mise/shims:${PATH}'
if [ "$(cat "$env_file" 2>/dev/null)" != "$line" ]; then
  printf '%s\n' "$line" > "$env_file.tmp"
  fitout run -- mv "$env_file.tmp" "$env_file"
fi
for dir in ${FITOUT_PARAM_TRUSTED:-}; do
  fitout run -- "$bin" settings add trusted_config_paths "${dir/#\~/$HOME}"
done
fitout finish --logout "Restart so the mise tools are on PATH everywhere (a logout may not be enough)."
