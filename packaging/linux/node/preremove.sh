#!/bin/sh
set -eu

# RPM passes 1 and Debian passes "upgrade" while replacing the package. The
# post-install script restarts the service after the new files are in place.
if [ "${1:-}" = upgrade ] || [ "${1:-}" = 1 ]; then
    exit 0
fi

if [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
    systemctl disable --now gullix-core.service >/dev/null 2>&1 || true
fi

exit 0
