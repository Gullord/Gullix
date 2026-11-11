# Multi-platform releases

Version 0.5.0 adds Linux and macOS desktop projects, architecture-specific
Windows packaging, a headless Linux node, and a Docker build definition.
The source repository remains private. Publish only reviewed binary packages
and the existing license notices to the download server.

## Build

Use **Build release packages** in GitHub Actions to build Windows amd64/arm64,
Linux amd64/arm64 desktops, a macOS universal app, and Docker image archives.
Successful artifacts remain private until downloaded and deployed to the site.
The workflow does not publish source, change repository visibility, or claim
Docker Hub ownership. Docker Hub publication requires registry credentials.

Local Windows builds use `gullix-windows/scripts/build-windows.ps1` with
`-Architecture amd64` or `arm64`. Use `build-release-ascii.ps1` when the source
path contains non-ASCII characters. Go 1.27, Flutter 3.47.6, Visual Studio C++
tools and Inno Setup 6 are required. ARM64 requires the corresponding VS tools.
Both Windows bundles include the official Wintun driver matching their CPU,
with a pinned archive SHA-256 and the driver license.

Run `bash gullix-windows/scripts/build-desktop.sh` on Linux or macOS. Linux
requires GTK3 development libraries, CMake, Ninja, Clang and Ayatana appindicator.
macOS requires Xcode. Its DMG uses a universal Go runtime and ad hoc signing;
Developer ID signing and Apple notarization require the owner's credentials.
The macOS release requires macOS 13 or later, matching the Go 1.27 runtime.

Build headless Linux amd64/arm64/armv7 archives with:

```powershell
./gullix-source/Gullix-core-main/deploy/node/build-release.ps1 -Version 0.5.0
```

These contain a network core, initializer and TUI, not a graphical client.
Unix executable permissions are explicitly set when packaging on Windows.

## V3s

The `hardware` branch at `1d769bdabe7fa0b156e184cb528f21fbf442188a` describes
an Allwinner V3s ARMv7 Cortex-A7 system with BusyBox init and persistent SD
storage. The armv7 node archive includes a BusyBox service and installer that
preserve `/var/lib/gullix`. The current hardware kernel has `CONFIG_TUN` disabled.
Keep virtual networking disabled; ordinary node/service forwarding is separate.
The soft Go memory limit is 24 MiB; this is not a total process-memory guarantee.
Physical-board memory, connectivity and reboot checks are required before
claiming hardware validation.

## Verification and deployment

Run core tests and vet, Dart analysis and Flutter tests before publishing.
Verify archive architecture, executable modes, initialization, core startup and
graceful shutdown. Native desktop tests require an actual platform runner.
Publish only successful artifacts and maintain checksums. Website buttons must
distinguish graphical clients, headless nodes, Docker archives and unavailable
platforms. Never turn a placeholder into a link before its artifact exists.

The old `X140J-patch-1-Linux` branch was archived at remote tag
`archive/X140J-patch-1-Linux-20261111` before deletion. The `hardware` branch
remains unchanged.

## Published downloads

The download site serves version 0.5.0 binary packages, a release manifest and
SHA-256 sums. The standalone guides in `gullix-website/release-guides/` cover
Linux desktop/node, V3s opkg installation, macOS and Docker persistent data.
`gullix-website/scripts/publish-download-pages.py` updates all eleven localized
pages from verified artifact metadata. It refuses to advertise an unverified
registry or missing artifact. The original static site is deployed separately
from the account portal; do not commit production snapshots or credentials.

`gullix-website/scripts/build-image-registry.py` validates Buildx archive blobs
and generates a read-only Nginx OCI registry for `2t2t.top/gullix/gullix`.
Both `latest` and `0.5.0` select native Linux amd64/arm64 images. Native runners
must pull, initialize, start and stop each architecture before publication.
No Docker Hub credentials are needed for this server registry.

The V3s opkg architecture is `v3s_armv7_glibc`. Both `.ipk` and the dedicated
V3s tarball install the same ARMv7 binaries and BusyBox service. Windows ARM64 and amd64 include their corresponding Wintun driver; enabling
TUN still requires sufficient privileges and real network validation.

## Release verification · 2026-11-11

Version 0.5.0 is published at the website download page in eleven languages.
The legacy Windows URL serves the new amd64 installer. All 21 binary and guide
files were verified by SHA-256 on the server before publishing. Public checks
passed for 14 downloadable packages, HTTP content lengths and byte ranges,
all eleven locale pages, 33 legacy account redirects, and the OCI index digest.
Desktop and mobile browser checks matched the published HTML to the release.
Nginx configuration validation passed; portal and lighthouse remained active.

Successful private GitHub Actions runs:

- `42985697226`: native Windows amd64 and ARM64, real core lifecycle integration,
  installers, ZIPs, matching signed Wintun drivers and per-file PE architecture.
- `42983179779`: macOS 13 deployment target, universal app and Go core,
  real native gateway integration, ad hoc code-signature verification and DMG.
- `42982632944`: public OCI pulls on native Linux amd64 and arm64, persistent
  identity initialization, container startup and graceful shutdown.
- `42980059544`: Linux desktop amd64/arm64 and original container builds.

Linux amd64/arm64/armv7 node archives passed ELF architecture and Unix mode
checks. The V3s opkg package passed independent Linux ar/tar inspection and shell
syntax validation. Its opkg architecture matches the existing hardware OS.
Physical V3s memory/network/reboot validation and Apple notarization remain
unperformed. The existing V3s kernel continues to have TUN disabled.

OCI index digest for both version 0.5.0 and latest:

```text
sha256:2bf3368a752a8051264a573896a1f94a74ed38d069904f3a4a5c3fa3f6641e71
```

The public `/downloads/release.json` records artifact sizes, checksums and the
verification runs. `/downloads/SHA256SUMS` covers all release payloads. Production
backups and generated verification reports stay outside Git.
