#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
OUT="${GULLIX_OUTPUT_DIR:-$ROOT/output}"
BR_OUT="$OUT/buildroot"
LINUX_OUT="$OUT/linux"
UBOOT_OUT="$OUT/u-boot"
INPUT="$OUT/image-input"
IMAGE="$OUT/v3s_sdcard.img"

command -v genimage >/dev/null 2>&1 || {
    echo "Missing host command: genimage" >&2
    exit 1
}
command -v mkimage >/dev/null 2>&1 || {
    echo "Missing host command: mkimage" >&2
    exit 1
}

rm -rf "$INPUT"
mkdir -p "$INPUT"
cp "$LINUX_OUT/arch/arm/boot/zImage" "$INPUT/zImage"
cp "$LINUX_OUT/arch/arm/boot/dts/sun8i-v3s-myboard.dtb" "$INPUT/"
mkimage -A arm -T script -C none -n "Gullix V3S boot" \
    -d "$ROOT/board/gullix/boot.cmd" "$INPUT/boot.scr"
cp "$UBOOT_OUT/u-boot-sunxi-with-spl.bin" "$INPUT/"
cp "$BR_OUT/images/rootfs.ext2" "$INPUT/rootfs.ext4"

rm -f "$IMAGE"
genimage \
    --config "$ROOT/board/gullix/genimage.cfg" \
    --inputpath "$INPUT" \
    --outputpath "$OUT" \
    --tmppath "$OUT/genimage-tmp"

mv "$OUT/sdcard.img" "$IMAGE"
sha256sum "$IMAGE" "$BR_OUT/images/rootfs.ext2" > "$OUT/SHA256SUMS"
