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
    expected = ((2048, 32768), (34816, 161792))
    for index, partition in enumerate(expected):
        offset = 446 + 16 * index + 8
        actual = struct.unpack_from("<II", image, offset)
        if actual != partition:
            raise SystemExit(f"partition {index + 1}: expected {partition}, got {actual}")
    print(f"IMAGE_SIZE={len(image)}")
    print(f"IMAGE_SHA256={hashlib.sha256(image).hexdigest()}")
    print("IMAGE_VERIFY_SUCCESS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
