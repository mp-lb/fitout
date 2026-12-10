#!/bin/bash
set -euo pipefail
downloads="${XDG_DOWNLOAD_DIR:-$HOME/Downloads}"
apps_dir="$HOME/Applications"
menu_dir="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
st=$FITOUT_STATE
target="$apps_dir/$FITOUT_PARAM_NAME"
desktop="$menu_dir/fitout-$FITOUT_LAYER.desktop"

file=$(ls -t "$downloads"/$FITOUT_PARAM_FROM 2>/dev/null | head -n 1)
[ -n "$file" ] || { echo "no file matching $FITOUT_PARAM_FROM in $downloads" >&2; exit 1; }

# Record before changing: folders that didn't exist, and what this creates.
[ -f "$st/absent-dirs" ] || for d in "$apps_dir" "$menu_dir"; do [ -e "$d" ] || echo "$d"; done > "$st/absent-dirs"
printf '%s\n' "$target" "$desktop" > "$st/paths"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp "$file" "$tmp/app.AppImage"
chmod +x "$tmp/app.AppImage"
(cd "$tmp" && ./app.AppImage --appimage-extract >/dev/null)
[ -x "$tmp/squashfs-root/AppRun" ] || { echo "$file: no AppRun after extracting" >&2; exit 1; }

mkdir -p "$apps_dir" "$menu_dir"
if [ -e "$target" ]; then fitout run -- rm -rf -- "$target"; fi
fitout run -- mv "$tmp/squashfs-root" "$target"

# Menu entry from the AppImage's own .desktop, pointed at the extracted app.
# APPDIR is set because AppRun otherwise looks for its folder using its first
# argument as a file name, which fails when the entry passes flags first.
src=$(find "$target" -maxdepth 1 -name '*.desktop' | head -n 1)
icon=$(find "$target" -maxdepth 1 \( -name '*.png' -o -name '*.svg' \) | head -n 1)
icon=${icon:-$target/.DirIcon}
if [ -n "$src" ]; then
  sed -e "s|^Exec=[^ ]*|Exec=env \"APPDIR=$target\" \"$target/AppRun\"|" -e '/^TryExec=/d' -e "s|^Icon=.*|Icon=$icon|" "$src" > "$tmp/entry"
else
  printf '[Desktop Entry]\nType=Application\nName=%s\nExec=env "APPDIR=%s" "%s/AppRun"\nIcon=%s\n' "$FITOUT_PARAM_NAME" "$target" "$target" "$icon" > "$tmp/entry"
fi
fitout run -- install -m 644 "$tmp/entry" "$desktop"
sha256sum "$file" | cut -d ' ' -f 1 > "$st/sha256"
