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

## Distribution interfaces

Release bundles must include architecture information, licenses and SHA-256
checksums. Desktop applications, headless nodes and container archives have
separate installation requirements. The V3s opkg architecture is
`v3s_armv7_glibc`; the package and tarball install the same ARMv7 runtime.

`scripts/build-image-registry.py` in the website module generates a read-only
OCI registry from verified Buildx archives. Its server and image references are
operator inputs. The registry verification workflow accepts an explicit image
reference and is disabled by default. Native runners should verify persistent
identity initialization, startup and graceful shutdown on both architectures.

Production download pages, publishing scripts, registry destinations, support
links and live deployment reports remain local or on the deployment server.
Source archives use the tracked technical files only.
