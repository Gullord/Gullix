# Hardware Notes

The hardware directory contains the board schematic reference and the
production Gerber export.

## V3S board interfaces

- Allwinner V3s application processor.
- SD card root storage.
- 100 Mbps Ethernet through the V3s EMAC and internal PHY path.
- USB host interface.
- RTL8723BS SDIO wireless module interface.
- UART console for recovery and first-boot diagnostics.

## SDIO wireless checks

The device tree maps the wireless module to the board SDIO controller. Before
debugging software, verify the module's power rails, enable level, reference
clock, ground, and SDIO CLK/CMD/D0-D3 continuity against the schematic.

The presence of the `r8723bs` module file alone does not prove that the
hardware has enumerated. A working board must show an SDIO device and then a
network interface such as `wlan0`.

## PCB files

`hardware/pcb/` contains the Gerber manufacturing export and drill files.
Review the included manufacturing note before sending the archive to a board
house.

## V3S system image

A prebuilt V3S SD-card image is available at
`hardware/releases/gullix-v3s-tui-0.7.5-1-20261204.img` (stored with Git LFS).
It is a 148 MiB image for the V3S board and was checked for the expected MBR,
boot partition, rootfs partition boundaries, and SHA-256 digest. Run
`python3 scripts/verify-image.py <image>` after downloading it. Confirm the
target SD card before writing; imaging overwrites its contents.

SHA-256: `c2501216b24bd029c5ea6c80f343482d81acca7e880d590bbc01d2edfe02ad44`.

This image is published unchanged at the owner's request. It contains the
original device account and network configuration; the repository is private.
Do not reuse it on a network or device unless those credentials and device
identities have been reviewed and rotated as appropriate.