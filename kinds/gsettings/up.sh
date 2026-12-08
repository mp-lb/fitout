#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
gsettings list-keys "$schema" >/dev/null 2>&1 || { echo "schema $schema is not installed" >&2; exit 1; }
mkdir -p "$st/old" "$st/added" "$st/removed" "$st/list-default"

while read -r key; do
  [ -n "$key" ] && record_old "$key"
done <<< "${FITOUT_PARAM_KEEP:-}"

while read -r key value; do
  [ -n "$key" ] || continue
  record_old "$key"
  fitout run -- gsettings set "$schema" "$key" "${value//\$\{HOME\}/$HOME}"
done <<< "${FITOUT_PARAM_SET:-}"

for op in add remove; do
  param="FITOUT_PARAM_${op^^}"
  while read -r key item; do
    [ -n "$key" ] || continue
    current=$(gsettings get "$schema" "$key")
    if [ "$op" = add ] && list_has "$current" "$item"; then continue; fi
    if [ "$op" = remove ] && ! list_has "$current" "$item"; then continue; fi
    dir=added; [ "$op" = remove ] && dir=removed
    if [ ! -e "$st/list-default/$key" ] && [ -n "$path" ] && [ -z "$(dconf read "$path$key")" ]; then
      touch "$st/list-default/$key"
    fi
    echo "$item" >> "$st/$dir/$key"
    fitout run -- gsettings set "$schema" "$key" "$(list_edit "$current" "$op" "$item")"
  done <<< "${!param:-}"
done
