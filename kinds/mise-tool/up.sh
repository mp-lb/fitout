#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
[ -x "$mise" ] || { echo "no mise; add a layer of kind mise and list it in needs" >&2; exit 1; }
# Record first, once: the previous default and what was installed.
[ -f "$st/previous-default" ] || global_value > "$st/previous-default"
[ -f "$st/installed-before" ] || installed_versions > "$st/installed-before"
fitout run -- "$mise" use --global --yes "$spec"
