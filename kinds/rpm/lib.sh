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
  python3 -I -c '
import fnmatch, itertools, json, re, subprocess, sys

repo, tag_pattern, asset_pattern = sys.argv[1:]
prefix = tag_pattern.split("*")[0]
best = None
for page in itertools.count(1):
    url = f"https://api.github.com/repos/{repo}/releases?per_page=100&page={page}"
    releases = json.loads(subprocess.check_output(["curl", "-fsSL", url]))
    for release in releases:
        tag = release["tag_name"]
        if release["draft"] or release["prerelease"] or not fnmatch.fnmatch(tag, tag_pattern):
            continue
        version = tag.removeprefix(prefix).lstrip("v") or tag.lstrip("v")
        # Some publishers leave preview tags marked as regular releases.
        if re.search(r"(?<=\d)[.-]?(alpha|beta|rc|dev|preview|nightly)(?:\d|[.-]|$)", version, re.I):
            continue
        # Prefer numbered versions over aliases such as "latest".
        # Compare numeric components, keeping the URL and checksum together.
        rank = tuple(int(n) if n.isdigit() else n for n in re.split(r"([0-9]+)", version))
        for asset in release["assets"]:
            if fnmatch.fnmatch(asset["name"], asset_pattern):
                digest = (asset.get("digest") or "").removeprefix("sha256:")
                candidate = (version[:1].isdigit(), rank, version, asset["browser_download_url"], digest)
                if best is None or candidate > best:
                    best = candidate
    if len(releases) < 100:
        break
if best:
    print(*best[2:], sep="\t")
' "$github" "$tag_pattern" "$asset_pattern"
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
