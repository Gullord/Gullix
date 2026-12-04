#!/bin/sh
set -eu

if [ "$#" -ne 3 ]; then
    echo 'Usage: sh build-v3s-kernel.sh FRESH_LICHEE_PI_LINUX_TREE HARDWARE_CHECKOUT OUTPUT_DIR' >&2
    exit 2
fi
kernel=$(CDPATH= cd -- "$1" && pwd)
board=$(CDPATH= cd -- "$2" && pwd)
mkdir -p "$3"
output=$(CDPATH= cd -- "$3" && pwd)
build="$output/build"
mkdir "$build"

board_patch="$board/patches/linux/working-tree.patch"
board_dts="$board/board/gullix/linux/sun8i-v3s-myboard.dts"
(cd "$kernel" && git apply --check "$board_patch" && git apply "$board_patch")
cp "$board_dts" "$kernel/arch/arm/boot/dts/"
cp "$board/configs/linux-gullix-v3s.config" "$build/.config"
"$kernel/scripts/config" --file "$build/.config" \
    --enable TUN --enable IPV6 --set-str LOCALVERSION '-v3s-custom-tui'

cross=${CROSS_COMPILE:-arm-linux-gnueabihf-}
cc=${CC:-${cross}gcc}
run_make() {
    make -C "$kernel" O="$build" ARCH=arm CROSS_COMPILE="$cross" CC="$cc" LOCALVERSION= "$@"
}
run_make olddefconfig
for option in CONFIG_TUN=y CONFIG_IPV6=y CONFIG_RTL8723BS=m; do
    grep -qx "$option" "$build/.config"
done
run_make -j "$(getconf _NPROCESSORS_ONLN)" zImage sun8i-v3s-myboard.dtb modules
release=$(run_make -s kernelrelease)
case "$release" in
    5.2.0-v3s-custom-tui) ;;
    *) echo "Unexpected V3s kernel release: $release" >&2; exit 1 ;;
esac

bundle="$output/Gullix-V3S-$release-kernel"
mkdir -p "$bundle/boot" "$bundle/source"
install -m 0644 "$build/arch/arm/boot/zImage" "$bundle/boot/zImage"
install -m 0644 "$build/arch/arm/boot/dts/sun8i-v3s-myboard.dtb" "$bundle/boot/"
run_make modules_install INSTALL_MOD_PATH="$bundle" INSTALL_MOD_STRIP=1
modules="$bundle/lib/modules/$release"
rm -f "$modules/build" "$modules/source"
vermagic=$(modinfo -b "$bundle" -k "$release" -F vermagic r8723bs)
case "$vermagic" in
    "$release "*) ;;
    *) echo "Wi-Fi module does not match $release: $vermagic" >&2; exit 1 ;;
esac
fdtget "$bundle/boot/sun8i-v3s-myboard.dtb" / compatible | grep -qw 'allwinner,sun8i-v3s'
install -m 0644 "$build/.config" "$bundle/source/linux.config"
install -m 0644 "$board_patch" "$board_dts" "$kernel/COPYING" "$bundle/source/"
printf 'Lichee-Pi/linux %s\nGullord/Gullix hardware %s\n' \
    "$(git -C "$kernel" rev-parse HEAD)" "$(git -C "$board" rev-parse HEAD)" > "$bundle/source/source-versions.txt"

archive="$output/$(basename "$bundle").tar.gz"
tar -C "$output" -czf "$archive" "$(basename "$bundle")"
(cd "$output" && sha256sum "$(basename "$archive")" > "$(basename "$archive").sha256")
printf '%s\n' "$archive"
