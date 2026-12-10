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

# key_files this|others: the local signing key files of this repository, or
# of every other enabled one.
key_files() {
  local which=$1
  if [ "$which" = this ]; then dnf repo info --all --json "$id"; else dnf repo info --json; fi 2>/dev/null |
    python3 -I -c '
import json, sys
which, id = sys.argv[1], sys.argv[2]
for r in json.load(sys.stdin):
    if (r["id"] == id) == (which == "this"):
        for k in r.get("gpg_key") or []:
            if k.startswith("file://"):
                print(k[len("file://"):])' "$which" "$id"
}

# Prints the fingerprints of the keys in the files named on stdin.
fingerprints() {
  local home
  home=$(mktemp -d)
  while read -r f; do
    [ -f "$f" ] && GNUPGHOME=$home gpg --batch --quiet --show-keys --with-colons "$f" 2>/dev/null |
      awk -F: '$1 == "fpr" { print tolower($10) }'
  done
  rm -rf "$home"
}

# Prints the id rpm knows the key with fingerprint $1 by, if it trusts it:
# the fingerprint, or its end in older rpm.
installed_key() {
  rpm -q gpg-pubkey --qf '%{version}\n' 2>/dev/null |
    awk -v f="$1" '{ n = length($1); if (n && substr(f, length(f) - n + 1) == $1) print $1 }'
}

# Stops rpm trusting the key rpm knows as $1.
untrust() {
  if rpmkeys --help 2>&1 | grep -q -- --delete; then
    fitout run -- sudo rpmkeys --delete "$1"
  else
    fitout run -- sudo rpm -e "gpg-pubkey-$1"
  fi
}
