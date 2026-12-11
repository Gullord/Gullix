#!/bin/sh
set -eu

data=/var/lib/gullix

if [ ! -f "$data/config/core.ini" ]; then
    install -d -m 0700 "$data"
    if ! /usr/lib/gullix/gullix-init \
        --dir "$data" \
        --name "$(hostname 2>/dev/null || printf 'gullix-node')" >/dev/null 2>&1; then
        printf 'gullix-node: could not initialize %s; run gullix-init manually.\n' "$data" >&2
    fi
fi

if [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload >/dev/null 2>&1 || true
    systemctl enable gullix-core.service >/dev/null 2>&1 || true
    systemctl restart gullix-core.service >/dev/null 2>&1 || true
fi

exit 0
