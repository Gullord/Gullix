#!/bin/sh
# Read-only snapshot; never unbind controllers or change GPIO levels.
printf '\n=== SYSTEM ===\n'
uname -a
uptime
printf '\n=== NETWORK ===\n'
ip link
ip -4 addr
ip route
for item in speed duplex carrier statistics/rx_errors statistics/tx_errors; do
    printf '%s: ' "$item"
    cat "/sys/class/net/eth0/$item" 2>/dev/null
done
printf '\n=== WIRELESS ===\n'
lsmod
iw dev
ls -la /sys/bus/sdio/devices/
printf '\n=== MMC1 ===\n'
readlink /sys/bus/platform/devices/1c10000.mmc/driver
cat /sys/kernel/debug/mmc1/ios 2>/dev/null
grep -E 'PG[0-5]' /sys/kernel/debug/pinctrl/1c20800.pinctrl/pinmux-pins 2>/dev/null
grep -E 'PG[0-5]' /sys/kernel/debug/pinctrl/1c20800.pinctrl/pinconf-pins 2>/dev/null
for prop in status compatible; do
    printf '%s: ' "$prop"
    tr '\000' ' ' < "/proc/device-tree/soc/mmc@1c10000/$prop"
    printf '\n'
done
printf '\n=== PACKAGES ===\n'
opkg list-installed
printf '\n=== MMC/WIFI KERNEL LOG ===\n'
dmesg | grep -Ei 'mmc|sdio|8723|wlan|firmware|clock|unprepared|disabled'
