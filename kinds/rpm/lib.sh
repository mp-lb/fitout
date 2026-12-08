# Shared by up.sh, down.sh and status.sh. Parameters arrive as FITOUT_PARAM_*.
pkg=$FITOUT_PARAM_PACKAGE
github=${FITOUT_PARAM_GITHUB:-}
tag_pattern=${FITOUT_PARAM_TAG:-*}
asset_pattern=${FITOUT_PARAM_ASSET:-}
key_url=${FITOUT_PARAM_KEY:-}
leaves=${FITOUT_PARAM_LEAVES:-}
groups=${FITOUT_PARAM_GROUPS:-}
alternatives=${FITOUT_PARAM_ALTERNATIVES:-}
downloads="${XDG_DOWNLOAD_DIR:-$HOME/Downloads}"
st=$FITOUT_STATE

# Prints "version<TAB>url<TAB>sha256" for the newest matching release asset.
latest_asset() {
  curl -fsSL "https://api.github.com/repos/$github/releases?per_page=100" |
    python3 -I -c '
import fnmatch, json, sys
tag_pattern, asset_pattern = sys.argv[1], sys.argv[2]
prefix = tag_pattern.split("*")[0]
for release in json.load(sys.stdin):
    if release["draft"] or release["prerelease"] or not fnmatch.fnmatch(release["tag_name"], tag_pattern):
        continue
    for asset in release["assets"]:
        if fnmatch.fnmatch(asset["name"], asset_pattern):
            version = release["tag_name"].removeprefix(prefix).lstrip("v")
            digest = (asset.get("digest") or "").removeprefix("sha256:")
            print(version, asset["browser_download_url"], digest, sep="\t")
            sys.exit()
' "$tag_pattern" "$asset_pattern"
}

# Prints the newest .rpm in ~/Downloads whose package name is $pkg.
find_download() {
  local f
  for f in "$downloads"/*.rpm; do
    [ -f "$f" ] || continue
    if [ "$(rpm -qp --qf '%{NAME}' "$f" 2>/dev/null)" = "$pkg" ]; then
      printf '%s\t%s\n' "$(rpm -qp --qf '%{VERSION}' "$f" 2>/dev/null)" "$f"
    fi
  done | sort -V | tail -n 1
}

newer() { [ "$1" != "$2" ] && [ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n 1)" = "$1" ]; }

# A path or glob exists?
present() { compgen -G "$1" >/dev/null || [ -L "$1" ]; }
