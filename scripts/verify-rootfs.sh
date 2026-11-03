#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
OUT="${GULLIX_OUTPUT_DIR:-$ROOT/output}"
ROOTFS="$OUT/buildroot/images/rootfs.ext2"

test -f "$ROOTFS"
e2fsck -fn "$ROOTFS"
test -f "$OUT/generated-rootfs-overlay/etc/ascii-art"
test -f "$OUT/generated-rootfs-overlay/etc/init.d/S44wifi-driver"
test -f "$OUT/generated-rootfs-overlay/etc/opkg/distfeeds.conf"
echo "ROOTFS_VERIFY_SUCCESS"
