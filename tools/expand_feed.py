"""Add compatible editors and diagnostic tools without changing the old image."""
import gzip
import hashlib
import shutil
import sys
from pathlib import Path

from make_feed import package


root = Path(sys.argv[1])
br = root / "buildroot-2023.02"
target = br / "output/target"
feed = root / "out/opkg-expanded-20261029/feed"
feed.mkdir(parents=True, exist_ok=True)
old = root / "out/rootfs_modules_rtl8723bs_fixed/opt/opkg"
for source in old.glob("*.ipk"):
    shutil.copy2(source, feed / source.name)
index = (old / "Packages").read_text()
files = [("usr/lib/libncursesw.so.6",
          (target / "usr/lib/libncursesw.so.6").read_bytes(), 0o755)]
for source in sorted((target / "usr/share/terminfo").rglob("*")):
    if source.is_file():
        files.append((source.relative_to(target).as_posix(), source.read_bytes(), 0o644))
files.append(("usr/share/licenses/ncurses/COPYING",
              (br / "output/build/ncurses-6.3-20221224/COPYING").read_bytes(), 0o644))
index += package(feed, "ncurses", "6.3-20221224-1", "v3s_armv7_glibc",
                 "Wide-character ncurses runtime and terminal definitions", files,
                 "MIT-with-advertising-clause")
index += package(feed, "nano", "7.2-1", "v3s_armv7_glibc",
                 "Nano text editor for the V3S glibc firmware", [
                     ("usr/bin/nano", (target / "usr/bin/nano").read_bytes(), 0o755),
                     ("usr/share/licenses/nano/COPYING",
                      (br / "output/build/nano-7.2/COPYING").read_bytes(), 0o644),
                 ], "GPL-3.0-or-later", depends="ncurses (>= 6.3)")
index += package(feed, "iw", "5.19-1", "v3s_armv7_glibc",
                 "Wireless nl80211 utility; uses libnl bundled in this firmware", [
                     ("usr/sbin/iw", (target / "usr/sbin/iw").read_bytes(), 0o755),
                     ("usr/share/licenses/iw/COPYING",
                      (br / "output/build/iw-5.19/COPYING").read_bytes(), 0o644),
                 ], "ISC")
(feed / "Packages").write_text(index)
(feed / "Packages.gz").write_bytes(gzip.compress(index.encode(), mtime=0))
hashes = "".join(f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n"
                 for p in sorted(feed.iterdir()) if p.is_file() and p.name != "SHA256SUMS")
(feed / "SHA256SUMS").write_text(hashes)
print(index)
