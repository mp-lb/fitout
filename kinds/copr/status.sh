#!/bin/bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
if added; then echo up; else echo down; fi
