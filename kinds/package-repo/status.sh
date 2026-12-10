#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
if [ "$(repo_status)" = enabled ]; then echo up; else echo down; fi
