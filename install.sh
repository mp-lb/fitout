#!/bin/sh
# Install the latest Fitout release.
#   curl -fsSL https://raw.githubusercontent.com/mp-lb/fitout/main/install.sh | sh
# Set FITOUT_INSTALL_DIR to change where the binary goes (default ~/.local/bin).
set -eu

repo="mp-lb/fitout"
install_dir="${FITOUT_INSTALL_DIR:-$HOME/.local/bin}"

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) echo "fitout: unsupported OS $(uname -s)" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "fitout: unsupported CPU $(uname -m)" >&2; exit 1 ;;
esac

archive="fitout_${os}_${arch}.tar.gz"
base="https://github.com/${repo}/releases/latest/download"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Downloading ${archive}"
curl -fsSL "${base}/${archive}" -o "${tmp}/${archive}"
curl -fsSL "${base}/checksums.txt" -o "${tmp}/checksums.txt"

expected="$(grep " ${archive}\$" "${tmp}/checksums.txt" | cut -d ' ' -f 1)"
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "${tmp}/${archive}" | cut -d ' ' -f 1)"
else
  actual="$(shasum -a 256 "${tmp}/${archive}" | cut -d ' ' -f 1)"
fi
if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
  echo "fitout: checksum mismatch for ${archive}" >&2
  exit 1
fi

tar -xzf "${tmp}/${archive}" -C "$tmp" fitout
mkdir -p "$install_dir"
mv "${tmp}/fitout" "${install_dir}/fitout"
chmod +x "${install_dir}/fitout"
echo "Installed $("${install_dir}/fitout" --version) to ${install_dir}/fitout"

case ":$PATH:" in
  *":${install_dir}:"*) ;;
  *) echo "Add ${install_dir} to your PATH to run fitout." ;;
esac
