cd "$HOME"
st=$FITOUT_STATE
plugin=$FITOUT_PARAM_PLUGIN
mkt=${plugin#*@}
installed() {
  claude plugin list --json 2>/dev/null | python3 -I -c 'import json,sys; sys.exit(0 if any(p["id"]==sys.argv[1] for p in json.load(sys.stdin)) else 1)' "$plugin"
}
has_marketplace() { claude plugin marketplace list 2>/dev/null | grep -qE "❯ $mkt\$|❯ $mkt "; }
cfg="$HOME/.claude"
traces=("$cfg/plugins/cache" "$cfg/plugins/installed_plugins.json" "$cfg/plugins/.last_inuse_sweep")
# Whether ~/.claude/settings.json has an enabledPlugins key.
has_enabled_key() {
  python3 -I -c 'import json,sys; sys.exit(0 if "enabledPlugins" in json.load(open(sys.argv[1])) else 1)' "$cfg/settings.json" 2>/dev/null
}
