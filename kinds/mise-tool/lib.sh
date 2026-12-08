mise="$HOME/.local/bin/mise"
export PATH="$HOME/.local/share/mise/shims:$PATH"
cd "$HOME"   # never pick up a project's mise.toml
st=$FITOUT_STATE
spec=$FITOUT_PARAM_TOOL
global_config="${XDG_CONFIG_HOME:-$HOME/.config}/mise/config.toml"

# The config key for a spec: drop a trailing @version and [options].
key=$spec
if [[ $spec =~ ^(.+[^:/])@([^@/]+)$ ]]; then key=${BASH_REMATCH[1]}; fi
key=${key%%\[*}

global_value() {
  [ -f "$global_config" ] || return 0
  python3 -I - "$global_config" "$key" <<'PY'
import sys, tomllib
v = tomllib.load(open(sys.argv[1], "rb")).get("tools", {}).get(sys.argv[2])
if isinstance(v, dict): v = v.get("version")
if isinstance(v, list): v = v[0]
if v: print(v)
PY
}
installed_versions() {
  "$mise" ls --installed --json "$key" 2>/dev/null |
    python3 -I -c 'import json,sys; [print(v["version"]) for v in json.load(sys.stdin)]' 2>/dev/null || true
}
