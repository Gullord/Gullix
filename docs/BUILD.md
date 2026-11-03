# Build Guide

## Host requirements

Use a Debian or Ubuntu workstation with:

```sh
sudo apt install build-essential bc bison flex git rsync cpio unzip \
  wget file python3 python3-pip ncurses-dev libssl-dev \
  device-tree-compiler u-boot-tools genimage e2fsprogs
```

Buildroot may request additional host packages when optional tools are
enabled. Run the Buildroot prerequisite check if a command is missing.

## Clean checkout

```sh
git clone --branch hardware git@github.com:Gullord/Gullix.git
cd Gullix
```

The checkout contains source and configuration, not a previous `output/`
directory. Buildroot downloads source archives into its download directory.
Keep that directory outside Git and reuse it between builds if desired.

## Build

```sh
./scripts/build.sh
```

The script:

1. Selects the Gullix Buildroot configuration.
2. Builds the Linux kernel and U-Boot source used by the board.
3. Applies the rootfs overlay.
4. Builds the root filesystem and boot files.
5. Places all generated files below `output/`.

The exact source revisions and configuration names are recorded in
`docs/SOURCE_VERSIONS.md`.

## Buildroot configuration

Do not edit `output/.config` as the long-term configuration. Change the
version-controlled defconfig under `configs/`, then regenerate:

```sh
make -C buildroot-2023.02 O="$PWD/output/buildroot" gullix_v3s_defconfig
make -C buildroot-2023.02 O="$PWD/output/buildroot" olddefconfig
```

The rootfs overlay contains:

- console prompt and system status output;
- the Gullix ASCII startup art;
- SSH server/client support;
- opkg configuration and the local package feed;
- Wi-Fi helper scripts and the RTL8723BS module loading service;
- root filesystem growth support for the card's actual size.

## Image assembly

The SD-card image uses the board boot partition followed by the ext4 root
partition. Use the repository image tool after a successful Buildroot build:

```sh
./scripts/assemble-image.sh
./scripts/verify-image.sh output/v3s_sdcard.img
```

Never write an image to a block device without checking the device name twice.
On Windows, use a verified SD-card imaging tool and eject the card cleanly.

## Offline package feed

The checked-in feed is a small board-specific feed. It is not a replacement
for the full Buildroot system and it must not be mixed with an incompatible
OpenWrt feed. To build or update it:

```sh
./scripts/build-feed.sh
```

The board uses glibc and ARMv7 hard-float packages. Packages must be rebuilt
with a compatible toolchain before adding them to the feed.

## Verification

Run the checks before distributing an image:

```sh
./scripts/verify-rootfs.sh
./scripts/verify-image.sh output/v3s_sdcard.img
```

Verification must include an ext4 read-only check, boot partition contents,
kernel module version compatibility, opkg index validity, and the SHA-256
manifest generated for the final artifacts.
