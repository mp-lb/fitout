id=$FITOUT_PARAM_ID
st=$FITOUT_STATE
# dnf config-manager keeps its settings here.
override=/etc/dnf/repos.override.d/99-config_manager.repo

# Prints the repository's status (enabled or disabled), or nothing if dnf
# doesn't know it.
repo_status() { dnf repo list --all 2>/dev/null | awk -v id="$id" 'NR > 1 && $1 == id { print $NF }'; }

# Prints the enabled= value the override file sets for the repository, if any.
override_value() {
  [ -f "$override" ] || return 0
  awk -v sec="[$id]" '/^\[/ { in_sec = ($0 == sec) } in_sec && /^enabled *=/ { sub(/^enabled *= */, ""); print }' "$override"
}
