#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

key_sha256=${FITOUT_PARAM_KEY_SHA256:-}
if [ -n "$key_sha256" ] && [ -z "$key_url" ]; then
  echo "$pkg: key-sha256 requires key" >&2
  exit 1
fi

# 1. Get the file and verify it, before changing anything.
if [ -n "$github" ]; then
  IFS=$'\t' read -r version url sha256 < <(latest_asset) || true
  [ -n "${url:-}" ] || { echo "$pkg: no release in $github matches $tag_pattern / $asset_pattern" >&2; exit 1; }
  [ -n "$sha256" ] || { echo "$pkg: GitHub publishes no checksum for $url; refusing" >&2; exit 1; }
  file=$(fitout fetch --sha256 "$sha256" "$url")
  echo "$pkg $version: checksum matches GitHub's."
else
  IFS=$'\t' read -r version file < <(find_download) || true
  [ -n "${file:-}" ] || { echo "$pkg: no .rpm for it in $downloads" >&2; exit 1; }
  [ -n "$key_url" ] || { echo "$pkg: a file from Downloads needs key: (the vendor's signing key)" >&2; exit 1; }
fi
[ "$(rpm -qp --qf '%{NAME}' "$file" 2>/dev/null)" = "$pkg" ] || { echo "$file is not the $pkg package" >&2; exit 1; }

# The vendor's key, in a throwaway keyring: nothing goes into the system's.
if [ -n "$key_url" ]; then
  mkdir "$tmp/keys"
  if [ -n "$key_sha256" ]; then
    key_file=$(fitout fetch --sha256 "$key_sha256" "$key_url")
    cp "$key_file" "$tmp/key.asc"
  else
    curl -fsSL "$key_url" -o "$tmp/key.asc"
  fi
  rpmkeys --dbpath "$tmp/keys" --import "$tmp/key.asc"
  LC_ALL=C rpmkeys --dbpath "$tmp/keys" --define "_pkgverify_level all" -K "$file" | grep -q 'digests signatures OK$' ||
    { echo "$pkg: signature check FAILED for $file" >&2; exit 1; }
  echo "$pkg $version: signed by its vendor."
fi

# 2. Record (first run only), before changing anything.
[ -f "$st/rpm-before" ] || rpm -qa | sort > "$st/rpm-before"
[ -f "$st/absent-leaves" ] || for p in $leaves; do present "$p" || echo "$p"; done > "$st/absent-leaves"
[ -f "$st/absent-groups" ] || for g in $groups; do getent group "$g" >/dev/null || echo "$g"; done > "$st/absent-groups"
[ -f "$st/absent-alternatives" ] ||
  for a in $alternatives; do alternatives --display "$a" >/dev/null 2>&1 || echo "$a"; done > "$st/absent-alternatives"
# Pinned verification keys belong only to the temporary database. A user
# may independently trust the same signer for several other applications.
if [ -n "$key_url" ] && [ -z "$key_sha256" ] && [ ! -f "$st/vendor-keys" ]; then
  rpm --dbpath "$tmp/keys" -q gpg-pubkey > "$st/vendor-keys"
fi

# 3. Install.
if [ "$FITOUT_MODE" = reinstall ]; then
  # DNF can exit zero without a transaction for a different build.
  target=$(rpm -qp --qf '%{NEVRA}' "$file")
  before=$(rpm -q --qf '%{DBINSTANCE}' "$target") || {
    echo "$target is not installed. Run fitout install without --reinstall to update." >&2
    exit 1
  }
  fitout run -- sudo dnf reinstall -y "$file"
  after=$(rpm -q --qf '%{DBINSTANCE}' "$target")
  if [ "$before" = "$after" ]; then
    echo "$pkg: DNF did not reinstall $target" >&2
    exit 1
  fi
else
  fitout run -- sudo dnf install -y "$file"
fi
