#!/usr/bin/env python3
"""Verify the Gullix SD-card image layout and root filesystem placement."""

import hashlib
import struct
import sys
from pathlib import Path


def main() -> int:
    if len(sys.argv) != 2:
        raise SystemExit(f"usage: {sys.argv[0]} IMAGE")
    image = Path(sys.argv[1]).read_bytes()
    if image[510:512] != b"\x55\xaa":
        raise SystemExit("missing MBR signature")
    if len(image) % 512:
        raise SystemExit("image size is not a whole number of sectors")

    boot = struct.unpack_from("<II", image, 446 + 8)
    if boot != (2048, 32768):
        raise SystemExit(f"boot partition: expected (2048, 32768), got {boot}")

    rootfs = struct.unpack_from("<II", image, 446 + 16 + 8)
    if rootfs[0] != 34816 or rootfs[1] == 0:
        raise SystemExit(f"invalid rootfs partition: {rootfs}")
    image_sectors = len(image) // 512
    if rootfs[0] + rootfs[1] != image_sectors:
        raise SystemExit(
            f"rootfs partition ends at sector {rootfs[0] + rootfs[1]}, "
            f"but image has {image_sectors} sectors"
        )
    print(f"IMAGE_SIZE={len(image)}")
    print(f"IMAGE_SHA256={hashlib.sha256(image).hexdigest()}")
    print("IMAGE_VERIFY_SUCCESS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
