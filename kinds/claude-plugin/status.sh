#!/bin/bash
source "$(dirname "$0")/lib.sh"
installed && echo up || echo down
