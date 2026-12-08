#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
for f in "$st"/old/*; do
  [ -f "$f" ] || continue
  key=$(basename "$f")
  if [ "$(cat "$f")" = "@default" ]; then
    fitout run -- gsettings reset "$schema" "$key"
  else
    fitout run -- gsettings set "$schema" "$key" "$(cat "$f")"
  fi
done
for dir in added removed; do
  for f in "$st/$dir"/*; do
    [ -f "$f" ] || continue
    key=$(basename "$f")
    while read -r item; do
      current=$(gsettings get "$schema" "$key")
      if [ "$dir" = added ] && list_has "$current" "$item"; then
        fitout run -- gsettings set "$schema" "$key" "$(list_edit "$current" remove "$item")"
      elif [ "$dir" = removed ] && ! list_has "$current" "$item"; then
        fitout run -- gsettings set "$schema" "$key" "$(list_edit "$current" add "$item")"
      fi
    done < "$f"
  done
done
# A list that started at its default and is back to it: reset, not set.
for f in "$st"/list-default/*; do
  [ -f "$f" ] || continue
  key=$(basename "$f")
  if [ "$(gsettings get "$schema" "$key")" = "$(default_of "$key")" ]; then
    fitout run -- gsettings reset "$schema" "$key"
  fi
done
