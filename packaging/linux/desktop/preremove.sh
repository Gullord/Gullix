#!/bin/sh
set -eu

# Keep the global enablement across upgrades; it is only removed on uninstall.
if [ "${1:-}" = upgrade ] || [ "${1:-}" = 1 ]; then
    exit 0
fi

if command -v systemctl >/dev/null 2>&1; then
    systemctl --global disable gullix-core.service >/dev/null 2>&1 || true
fi

exit 0
