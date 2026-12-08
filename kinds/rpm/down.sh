#!/bin/bash
# Removes the package (dnf also removes dependencies it pulled in, once
# nothing else needs them), then whatever its own scripts left behind.
set -euo pipefail
source "$(dirname "$0")/lib.sh"

if rpm -q "$pkg" >/dev/null 2>&1; then
  fitout run -- sudo dnf remove -y "$pkg"
fi
# Vendor keys dnf imported later (on the first update from a vendor repo).
while read -r key; do
  if rpm -q "$key" >/dev/null 2>&1 && ! grep -qx "$key" "$st/rpm-before"; then
    fitout run -- sudo rpm -e "$key"
  fi
done < <(cat "$st/vendor-keys" 2>/dev/null)
# Alternatives Electron's uninstall script fails to remove.
while read -r a; do
  if alternatives --display "$a" >/dev/null 2>&1; then
    fitout run -- sudo alternatives --remove-all "$a"
  fi
done < <(cat "$st/absent-alternatives" 2>/dev/null)
while read -r glob; do
  for p in $glob; do
    if [ -e "$p" ] || [ -L "$p" ]; then fitout run -- sudo rm -rf -- "$p"; fi
  done
done < <(cat "$st/absent-leaves" 2>/dev/null)
while read -r g; do
  if getent group "$g" >/dev/null; then fitout run -- sudo groupdel "$g"; fi
done < <(cat "$st/absent-groups" 2>/dev/null)
