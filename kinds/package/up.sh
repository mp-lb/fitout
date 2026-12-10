#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
names=$FITOUT_PARAM_NAMES
[ -f "$st/added" ] || for n in $names; do rpm -q "$n" >/dev/null 2>&1 || echo "$n"; done > "$st/added"
# Signing keys (gpg-pubkey) aren't packages to upgrade: a new one is a new
# key, which the repository's layer looks after.
installed() { rpm -qa --qf '%{NAME} %{VERSION}-%{RELEASE}\n' | grep -v '^gpg-pubkey ' | sort; }
before=$(installed)
if [ "$FITOUT_MODE" = reinstall ]; then
  fitout run -- sudo dnf reinstall -y $names
else
  fitout run -- sudo dnf install -y $names
fi
# dnf may upgrade packages already installed to keep versions in step (vim-
# enhanced upgrades vim-minimal). Down can't downgrade them, so say so.
after=$(installed)
upgraded=$(comm -13 <(echo "$before") <(echo "$after") | cut -d ' ' -f 1 |
  grep -xF -f <(echo "$before" | cut -d ' ' -f 1) | sort -u | tr '\n' ' ' || true)
if [ -n "$upgraded" ]; then
  fitout finish "$FITOUT_LAYER also upgraded packages already installed; down won't downgrade them: $upgraded"
fi
