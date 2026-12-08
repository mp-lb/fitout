#!/bin/bash
source "$(dirname "$0")/lib.sh"
if ! rpm -q "$pkg" >/dev/null 2>&1; then echo down; exit 0; fi
have=$(rpm -q --qf '%{VERSION}' "$pkg")
echo "up $have"
if [ -n "$github" ]; then
  available=$(latest_asset 2>/dev/null | cut -f 1)
else
  available=$(find_download | cut -f 1)
fi
if [ -n "$available" ] && newer "$available" "$have"; then echo "available $available"; fi
