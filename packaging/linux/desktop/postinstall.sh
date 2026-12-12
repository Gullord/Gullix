#!/bin/sh
set -eu

# The unit is globally enabled for all users. It only starts after the GUI has
# created an identity, so a fresh install does not fail before first launch.
if command -v systemctl >/dev/null 2>&1; then
    systemctl --global enable gullix-core.service >/dev/null 2>&1 || true
fi

exit 0
