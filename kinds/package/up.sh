#!/bin/bash
set -euo pipefail
st=$FITOUT_STATE
names=$FITOUT_PARAM_NAMES
present() { rpm -q "$1" >/dev/null 2>&1; }
# Record before changing: every name that isn't installed now and isn't
# listed yet. Checked on every up, so a rerun after an interrupted run, or a
# name added since, is recorded too.
touch "$st/added"
for n in $names; do
  present "$n" || grep -qxF "$n" "$st/added" || echo "$n" >> "$st/added"
done
# Signing keys (gpg-pubkey) aren't packages to upgrade: a new one is a new
# key, which the repository's layer looks after.
installed() { rpm -qa --qf '%{NAME} %{VERSION}-%{RELEASE}\n' | grep -v '^gpg-pubkey ' | sort; }
before=$(installed)
# dnf reinstall refuses a name that isn't installed, so reinstall the ones
# that are and install the rest.
missing=() have=()
for n in $names; do if present "$n"; then have+=("$n"); else missing+=("$n"); fi; done
if [ "$FITOUT_MODE" = reinstall ] && [ ${#have[@]} -gt 0 ]; then
  fitout run -- sudo dnf reinstall -y "${have[@]}"
  [ ${#missing[@]} -eq 0 ] || fitout run -- sudo dnf install -y "${missing[@]}"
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
