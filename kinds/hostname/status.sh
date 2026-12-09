#!/bin/bash
# up when the static name is the one asked for.
[ "$(hostnamectl hostname --static 2>/dev/null)" = "$FITOUT_PARAM_HOSTNAME" ] && echo up || echo down
