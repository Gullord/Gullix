# Gullix V3S Hardware

This repository contains the reproducible core of the Gullix V3S embedded
Linux build. It is intended for source control and for rebuilding the system
on a new Linux workstation.

The repository contains:

- Buildroot source and the Gullix board configuration.
- The Linux kernel and U-Boot source trees used by the board.
- Board device trees, kernel configurations, boot files, and rootfs overlay.
- Build, image assembly, package-feed, and verification tools.
- Schematic documentation and the production Gerber PCB archive.

Generated output is intentionally not tracked. This includes Buildroot
downloads, compiler caches, output directories, SD-card images, QEMU test
rootfs trees, and temporary logs. These files are reproducible and are too
large or too machine-specific for the source repository.

## Repository layout

```text
buildroot-2023.02/       Buildroot source
linux/                   Linux kernel source and Gullix changes
u-boot/                  U-Boot source and Gullix changes
board/gullix/            Board files and rootfs overlay
configs/                 Reproducible Buildroot, Linux, and U-Boot configs
patches/                 Reviewable source changes
scripts/                 Build, image, feed, and verification tools
hardware/schematic/      Schematic image and notes
hardware/pcb/            Gerber manufacturing archive and notes
docs/                    Build and hardware documentation
```

## Quick start

Use a supported Debian or Ubuntu host with a working ARM cross-build toolchain
package set. Install the host packages listed in `docs/BUILD.md`, then run:

```sh
git clone --branch hardware git@github.com:Gullord/Gullix.git
cd Gullix
./scripts/build.sh
```

The build script creates all generated files below `output/`. It does not
modify the source tree and does not require the original build server path.

The resulting root filesystem is produced by Buildroot. U-Boot and Linux
artifacts are built from the checked-in source and board configurations. The
image assembly and verification steps are documented in `docs/BUILD.md`.

## Hardware

The schematic and PCB files are in `hardware/`. The PCB archive is a Gerber
manufacturing export, not an editable CAD project. If the editable CAD
project becomes available, add it beside the Gerber archive and update
`hardware/pcb/README.md`.

## Security

Do not commit passwords, private keys, board login credentials, Wi-Fi
passwords, SSH host keys, or machine-specific server addresses. Use
environment variables or command-line parameters for local deployment.

## Current board scope

The supported target is the custom Gullix V3S board using the Allwinner V3s,
the working 100 Mbps EMAC interface, USB host support, SDIO RTL8723BS support,
SSH, and the local opkg feed. Wireless enumeration still depends on the
physical module power, clock, enable, and SDIO signal wiring.
