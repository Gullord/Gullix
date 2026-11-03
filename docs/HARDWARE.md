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
