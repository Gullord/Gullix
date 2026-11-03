"""Build an indexed IPK feed from the matching cross-compiled tree binary."""
import gzip
import hashlib
import io
import subprocess
import sys
import tarfile
from pathlib import Path


def tar_gz(files):
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode="w") as archive:
        for name, data, mode in files:
            info = tarfile.TarInfo("./" + name)
            info.size = len(data)
            info.mode = mode
            info.mtime = 1793232000
            archive.addfile(info, io.BytesIO(data))
    return gzip.compress(buffer.getvalue(), mtime=0)


def package(output, name, version, arch, description, files, license_name, depends=None):
    filename = f"{name}_{version}_{arch}.ipk"
    control = (
        f"Package: {name}\nVersion: {version}\nArchitecture: {arch}\n"
        "Maintainer: V3S local build\nSection: utils\nPriority: optional\n"
        f"License: {license_name}\nInstalled-Size: {(sum(len(f[1]) for f in files) + 1023) // 1024}\n"
        f"Description: {description}\n"
    )
    if depends:
        control += f"Depends: {depends}\n"
    work = output.parent / ("ipk-work-" + name)
    work.mkdir(exist_ok=True)
    (work / "debian-binary").write_bytes(b"2.0\n")
    (work / "control.tar.gz").write_bytes(tar_gz([("control", control.encode(), 0o644)]))
    (work / "data.tar.gz").write_bytes(tar_gz(files))
    subprocess.run(["ar", "rcD", str(output / filename), "debian-binary",
                    "control.tar.gz", "data.tar.gz"], cwd=work, check=True)
    data = (output / filename).read_bytes()
    return (control + f"Filename: {filename}\nSize: {len(data)}\n"
            f"MD5Sum: {hashlib.md5(data).hexdigest()}\n"
            f"SHA256sum: {hashlib.sha256(data).hexdigest()}\n\n")


def main():
    source, netcheck, feed = map(Path, sys.argv[1:])
    feed = feed.resolve()
    feed.mkdir(parents=True, exist_ok=True)
    index = package(feed, "tree", "2.0.2-1", "v3s_armv7_glibc",
                    "Display directory contents in a tree-like format", [
                        ("usr/bin/tree", (source / "tree").read_bytes(), 0o755),
                        ("usr/share/licenses/tree/LICENSE", (source / "LICENSE").read_bytes(), 0o644),
                    ], "GPL-2.0-or-later")
    index += package(feed, "v3s-netcheck", "1.0-1", "all",
                     "Read-only network and PHY diagnostics for this V3S image", [
                         ("usr/bin/v3s-netcheck", netcheck.read_bytes(), 0o755),
                     ], "MIT")
    (feed / "Packages").write_text(index, encoding="utf-8")
    (feed / "Packages.gz").write_bytes(gzip.compress(index.encode(), mtime=0))
    print(index)


if __name__ == "__main__":
    main()
