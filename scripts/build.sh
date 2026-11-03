#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
BR="$ROOT/buildroot-2023.02"
LINUX="$ROOT/linux"
UBOOT="$ROOT/u-boot"
OUT="${GULLIX_OUTPUT_DIR:-$ROOT/output}"
BR_OUT="$OUT/buildroot"
LINUX_OUT="$OUT/linux"
UBOOT_OUT="$OUT/u-boot"
GENERATED_OVERLAY="$OUT/generated-rootfs-overlay"

need() {
    command -v "$1" >/dev/null 2>&1 || {
        echo "Missing host command: $1" >&2
        exit 1
    }
}

for tool in make gcc g++ bc bison flex rsync cpio file python3; do
    need "$tool"
done

mkdir -p "$OUT" "$BR_OUT" "$LINUX_OUT" "$UBOOT_OUT"
rm -rf "$GENERATED_OVERLAY"
mkdir -p "$GENERATED_OVERLAY"
rsync -a "$ROOT/board/gullix/rootfs-overlay/" "$GENERATED_OVERLAY/"

make -C "$BR" O="$BR_OUT" gullix_v3s_defconfig
make -C "$BR" O="$BR_OUT"

HOST_BIN="$BR_OUT/host/bin"
CROSS="$HOST_BIN/arm-buildroot-linux-gnueabihf-"

make -C "$LINUX" O="$LINUX_OUT" ARCH=arm CROSS_COMPILE="$CROSS" gullix_v3s_defconfig
make -C "$LINUX" O="$LINUX_OUT" ARCH=arm CROSS_COMPILE="$CROSS" zImage dtbs modules
make -C "$LINUX" O="$LINUX_OUT" ARCH=arm CROSS_COMPILE="$CROSS" \
    modules_install INSTALL_MOD_PATH="$GENERATED_OVERLAY"

make -C "$UBOOT" O="$UBOOT_OUT" CROSS_COMPILE="$CROSS" v3s_myboard_defconfig
make -C "$UBOOT" O="$UBOOT_OUT" CROSS_COMPILE="$CROSS" -j"$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 1)"

BR_OVERLAY_ESCAPED=$(printf '%s' "$GENERATED_OVERLAY" | sed 's/[\/&]/\\&/g')
sed -i "s#^BR2_ROOTFS_OVERLAY=.*#BR2_ROOTFS_OVERLAY=\"$BR_OVERLAY_ESCAPED\"#" "$BR_OUT/.config"
make -C "$BR" O="$BR_OUT" olddefconfig
make -C "$BR" O="$BR_OUT"

"$ROOT/scripts/assemble-image.sh"
echo "Gullix build completed: $OUT/v3s_sdcard.img"
