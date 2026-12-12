<div align="center">

<img src="icon.png" alt="Gullix" width="96">

# Gullix

**A peer-to-peer network for personal devices, shared services and private networks.**

[简体中文](README.md) · **English**

[![Website](https://img.shields.io/badge/website-2t2t.top-1F6FEB?style=flat-square&logo=googlechrome&logoColor=white)](https://2t2t.top)
![Version](https://img.shields.io/badge/version-26.1-2563EB?style=flat-square)
![License](https://img.shields.io/badge/license-AGPL--3.0-3DA639?style=flat-square)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20Android-4B5563?style=flat-square)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![Flutter](https://img.shields.io/badge/Flutter-3.47.6-02569B?style=flat-square&logo=flutter&logoColor=white)

[Website](https://2t2t.top) · [Features](#features) · [Screenshots](#screenshots) · [Terminal workspace](#terminal-workspace-tui) · [Download](#download) · [Quick start](#quick-start) · [Architecture](#architecture) · [Build from source](#build-from-source) · [Changelog](CHANGELOG.md)

</div>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/hero-en-dark.png">
    <img alt="Gullix desktop client overview" src="docs/images/hero-en.png" width="92%">
  </picture>
</p>

Gullix gives each device its own identity, connects nodes once both sides approve, and shares local TCP/UDP services with trusted devices. Lighthouses assist with discovery and hole punching. Devices can connect directly over QUIC or relay traffic through a shared lighthouse that supports relaying.

The network core originates from **[X140J/Gullix-core](https://github.com/X140J/Gullix-core)** and continues to evolve here. Gullix offers a Flutter graphical client and a terminal user interface (TUI) that both manage the Go core through its local control interface.

This repository holds the sources, protocols, tests and build tooling for the client and the network core. Account activation and the web portal ([2t2t.top](https://2t2t.top)) are provided by a separately deployed service whose source is not part of this repository.

## Features

- **One client, four platforms**: Windows amd64/arm64, Linux amd64/arm64, macOS 13+ Universal, and Android arm64-v8a/x86_64.
- **Device-owned identity**: Ed25519 keys are generated locally and nodes are addressed by public key. The private key never leaves the device.
- **Mutually approved connections**: connect over a reachable address or find the peer by public key through a lighthouse, then establish a QUIC link only after both allowlists agree.
- **Service sharing**. Publish local TCP/UDP services to trusted devices or map remote services to a local IPv4 or IPv6 address. Mappings listen on loopback by default.
- **Lighthouse discovery**: pinned public keys, candidate pool probing, and automatic switching based on success rate and latency jitter.
- **Virtual networking**: once both sides enable TUN, agree on a virtual IPv4 address and reach the peer across networks.
- **Home network VPN**. In the graphical client, open **Settings → Home network VPN**. Choose the gateway’s directly connected private IPv4 subnets and grant access by device. On the remote device, select the subnets to join, then use the original LAN addresses for TCP and UDP services. Enable TUN on both devices.
- **Terminal workspace**. Manage nodes with the keyboard on Windows, Linux, Allwinner V3s or Docker. The TUI can connect to a core kept running by systemd or another service manager.
- **Open source**: AGPL-3.0, with architecture docs, tests and a multi-platform release pipeline.

## Screenshots

<p align="center">
  <img src="docs/images/tour-en.png" alt="Gullix devices, services and settings pages" width="92%">
</p>

The interface supports light, dark and system themes, adapts from a full sidebar to a narrow icon rail, and switches between Simplified Chinese and English. The desktop screenshots above come from the client's browser demo mode, which uses in-memory sample data.

### Android client

<p align="center">
  <img src="docs/images/android-overview.jpg" alt="Gullix Android client overview showing core status and a network summary" width="280">
</p>

## Terminal workspace (TUI)

<p align="center">
  <img src="docs/images/tui-overview.png" alt="Gullix terminal workspace overview showing core status, live traffic and network diagnostics" width="92%">
</p>

See live traffic and connection topology, approve incoming requests, manage device trust, and publish or map TCP/UDP services. Press `1`–`7` for Overview, Devices, Services, Topology, Approvals, Activity and Settings. Press `:` for the command palette or `?` for shortcuts. Switch languages with `:language zh-CN` or `:language en`.

**Windows.** Run the TUI installer for your architecture and open **Gullix TUI** from the Start menu. On the Overview page, press `a` to create a device identity, then press `a` again to start the core. To use an existing identity, launch `gullix-tui.exe --data-dir "C:\path\to\Gullix"`.

**Linux.** Extract the node package for your architecture and run these commands from the extracted directory. Enter `:start` in the TUI to start the core.

~~~sh
sh install.sh --name MyNode
"$HOME/.local/bin/gullix-tui"
~~~

For a persistent node, run `sh install.sh --service --name MyNode` from a systemd user session, then open the TUI. Press `q` to quit and stop any core the TUI started. A core started by systemd or another service manager continues running. Use `gullix-tui --data-dir DIR --status` to get core status as JSON.

Get packages from the [download section](#download). The [terminal workspace guide](gullix-source/Gullix-core-main/deploy/node/README.md) covers packaging, the full shortcut list and V3s Buildroot installation. The [Docker TUI guide](gullix-source/Gullix-core-main/deploy/node/DOCKER.md) covers containers and persistent volumes.

## Download

Get Gullix from the [official download page](https://2t2t.top/download.html), which shows the packages, checksums and installation instructions for each platform. Visit [GitHub Releases](https://github.com/Gullord/Gullix/releases/latest) for the latest version and release notes.

| Platform | Packages | Notes |
| --- | --- | --- |
| Windows 10 and later | Graphical installer or portable ZIP (amd64 / arm64); TUI installer (amd64 / arm64) | Choose arm64 for Snapdragon and other ARM devices. TUI node packages remain on the 0.7.5 series. |
| macOS 13 and later | Universal DMG | Supports Apple Silicon and Intel. See the release guide below for first-launch details. |
| Linux | Graphical client tar.gz, deb, rpm and pkg.tar.zst (amd64 / arm64); TUI node packages (amd64 / arm64 / armv7; deb/rpm/pkg for amd64 / arm64) | The graphical client's tray icon needs AppIndicator. deb/rpm/pkg installations register a systemd service automatically. |
| Android 7.0 and later | APK | Supports arm64-v8a and x86_64. Download the signed release APK from the official download page. |
| Allwinner V3s | ARMv7 tar.gz or opkg package | TUI node packages remain on the 0.7.5 series and include BusyBox service support. |
| Docker | TUI image archive (amd64 / arm64) | Import the image with `docker load`. |

The graphical and Android clients are currently **26.1**. TUI node and Docker packages are on **0.7.5**. See the official download page for available files, the latest version and SHA-256 checksums. Platform details such as the macOS first launch and Linux tray dependency are in [Multi-platform releases](docs/MULTIPLATFORM_RELEASES.md).

### Linux packages

The Linux desktop client is available as `deb`, `rpm` and `pkg.tar.zst`. Download the matching architecture from the `desktop-linux-amd64` or `desktop-linux-arm64` artifact of [Build release packages](https://github.com/Gullord/Gullix/actions/workflows/release.yml):

~~~sh
sudo apt install ./Gullix-<version>-linux-amd64.deb
sudo dnf install ./Gullix-<version>-linux-amd64.rpm
sudo pacman -U ./Gullix-<version>-linux-amd64.pkg.tar.zst
~~~

The desktop package installs under `/opt/gullix` and provides `/usr/bin/gullix`, an application menu entry and the systemd **user** unit `gullix-core.service`. The post-install script enables the unit globally. After the client creates its identity, the unit starts at the next login; start it in the current session with `systemctl --user start gullix-core.service`. The user service shares `~/.local/share/top.t2t.gullix.gullix_desktop/Gullix` with the GUI but runs as the normal user, so TUN still needs administrator privileges. While the service is running the GUI attaches to it; stop the core with `systemctl --user stop gullix-core.service`.

The headless node package is `gullix-node`, available in the same three formats. Download it from the `gullix-tui-linux` artifact of [Build and verify Gullix TUI](https://github.com/Gullord/Gullix/actions/workflows/tui.yml):

~~~sh
sudo apt install ./Gullix-node-<version>-linux-amd64.deb
sudo systemctl status gullix-core.service
sudo gullix-tui --data-dir /var/lib/gullix --status
~~~

The node package installs under `/usr/lib/gullix`. On first install it creates a root-owned identity in `/var/lib/gullix` and enables and starts the system service `gullix-core.service`. Removal stops and disables the service but keeps `/var/lib/gullix`. The desktop and node packages conflict because both listen on `127.0.0.1:9000`; use the node package for a persistent TUN-capable node.

<p>
  <a href="https://2t2t.top/download.html"><img alt="Download from the Gullix website" src="https://img.shields.io/badge/Download-Gullix%20website-1F6FEB?style=for-the-badge" height="36"></a>
  <a href="https://github.com/Gullord/Gullix/releases/latest"><img alt="View the latest GitHub release" src="https://img.shields.io/badge/GitHub-Latest%20release-181717?style=for-the-badge&logo=github" height="36"></a>
</p>

## Quick start

### Desktop client

~~~powershell
git clone https://github.com/Gullord/Gullix.git
cd Gullix/gullix-windows
flutter pub get
./scripts/build-core.ps1
flutter run -d windows
~~~

On first launch, create an identity or pick an existing data directory, then import the activation key issued by the account service. The device private key, activation key, local IPC passkey and device token serve different purposes and are not interchangeable.

The client connects to the official account service at `https://2t2t.top` by default (defined in `account/client.go`). Register at the [website](https://2t2t.top), verify your email and import the activation key it issues. To use your own deployment, set the environment variable before starting the client:

~~~powershell
$env:GULLIX_PORTAL_URL = 'https://portal.example.com'
~~~

Loopback HTTP is accepted for development only; every other address must use HTTPS.

### Lighthouses

Running a lighthouse needs a Linux host with a public UDP entry point: the install script writes the service configuration, starts the service and prints its public key, after which the address and key are registered with the [public lighthouse pool](https://2t2t.top/lighthouse-pool.html). Clients pin the public key and pick a discovery service from their probe results. Deployment steps, rate limits and troubleshooting are in the [lighthouse guide](gullix-source/Gullix-core-main/deploy/lighthouse/README.md).

## Architecture

```mermaid
flowchart TB
    User[User] --> Desktop[Flutter desktop client]
    User --> Terminal[Terminal workspace]
    Desktop -->|HTTPS activation and lighthouse pool| Portal[Account service · separate deployment]
    Desktop -->|TLS gRPC + local passkey| CoreA[Local Go core]
    Terminal -->|TLS gRPC + local passkey| CoreA
    CoreA <-->|Node registration and key lookup| Lighthouse[Lighthouse node]
    CoreB[Peer Go core] <-->|Node registration and key lookup| Lighthouse
    CoreA <-->|QUIC node link / TCP and UDP forwarding| CoreB
    CoreB --> Service[Remote application service]
```

| Component | Responsibility |
| --- | --- |
| Network core | Node identity, QUIC links, allowlist trust, lighthouse discovery, events, TCP/UDP forwarding and the TUN interface |
| Desktop client | Talks to the local core over TLS gRPC, manages devices, services, status, theme and tray, and supervises the core process |
| Terminal workspace | Uses local TLS gRPC to manage nodes, services and access approvals. Can start the core or connect to one already running |
| Account service | Registration, email verification, activation keys, device binding and pre-start status checks (deployed separately) |
| Lighthouse | Provides address discovery and connection brokering by public key, and forwards traffic when relaying is enabled. Devices approve access on both sides |

The core and the local UI use a dedicated control protocol: the inter-node protocol and the local gRPC control surface are defined separately. The initializer creates the data directory and device identity explicitly and refuses to overwrite an existing one. Protocols and connection flows are covered in [Architecture and workflows](docs/ARCHITECTURE.md).

## Build from source

| Requirement | Version and purpose |
| --- | --- |
| Go | The module declares `go 1.27.0`; builds the core, initializer and TUI |
| Flutter / Dart | Release builds use Flutter 3.47.6; Dart `>=3.10.0 <4.0.0` for the desktop and Android clients |
| Visual Studio 2022 / Build Tools | C++ desktop workload, MSVC, CMake and the Windows SDK for the Windows client |
| Inno Setup 6 | Produces the Windows installer |
| Android SDK 36 / NDK 28.2.13676358 / JDK 17 | Builds the APK |

~~~powershell
# Windows graphical client and installer (run from the repository root)
./gullix-windows/scripts/build-windows.ps1

# Go core, identity initializer and TUI
cd gullix-source/Gullix-core-main
New-Item -ItemType Directory -Path dist -Force
go build -trimpath -o dist/gullix-core.exe .
go build -trimpath -o dist/gullix-init.exe ./cmd/init
go build -trimpath -o dist/gullix-tui.exe ./cmd
~~~

~~~bash
# Linux / macOS desktop client
bash gullix-windows/scripts/build-desktop.sh
~~~

~~~powershell
# Linux node packages (run in PowerShell from the repository root)
./gullix-source/Gullix-core-main/deploy/node/build-release.ps1 -Version 0.7.5
~~~

When the working directory contains non-ASCII characters, stage the build in a separate ASCII path:

~~~powershell
./gullix-windows/scripts/build-release-ascii.ps1 -BuildRoot 'C:/GullixBuild' -Flutter 'C:/path/to/flutter/bin/flutter.bat'
~~~

The Windows scripts locate the core sources by relative path, so keep the repository layout intact. TUN needs a Wintun runtime matching the target architecture together with its license. macOS Developer ID signing and notarization require the account owner's credentials; current releases are ad hoc signed.

## Repository layout

~~~text
Gullix/
├── gullix-source/Gullix-core-main/      # Go network core
│   ├── main.go                         # Long-running core entry point
│   ├── cmd/                            # TUI entry, identity init and account tools
│   ├── tui/                            # Terminal interface and core process management
│   ├── account/  auth/  desktopinit/    # Account API, keys and signing, data directory setup
│   ├── engine/  core_grpc/  jetty_grpc/ # Local control surface and inter-node protocol
│   ├── jetty_nat/                      # Networking, discovery, trust and forwarding
│   ├── tun/                            # Virtual adapter and tunnel
│   ├── integration/                    # Integration tests with a real core process
│   └── deploy/                         # Lighthouse, node and V3s deployment material
├── gullix-windows/                     # Flutter client (Windows/Linux/macOS/Android/web)
│   ├── lib/core/  lib/ui/              # Gateway and state, interface
│   ├── scripts/  installer/            # Core, GUI, packaging and integration scripts
│   └── test/                           # UI, state and core integration tests
├── docs/                               # Architecture, release and verification docs
└── .github/workflows/                  # Release, TUI, V3s and release verification pipelines
~~~

## Tests and verification

~~~powershell
# Network core
cd gullix-source/Gullix-core-main
go test ./...
go vet ./...

# Client: enter the module from the repository root
cd gullix-windows
flutter analyze
flutter test
./scripts/verify-integration.ps1
~~~

Native integration and lighthouse tests are opt-in through `GULLIX_NATIVE_SMOKE=1` and `GULLIX_LIGHTHOUSE_SMOKE=1`; Go process tests take the core binary from `GULLIX_TEST_BINARY`. A plain `go test` does not replace those process-level tests. Account API testing needs a separate account service instance, with credentials kept outside the repository. Scope and verified/unverified items are listed in [Verification](docs/VERIFICATION.md).

## Security and data handling

- Device private keys are generated and stored locally; never share them through messages or source code.
- The local control interface uses TLS and a passkey and should stay bound to loopback.
- Pinned lighthouse public keys authenticate the discovery service; a lighthouse never grants a peer access to your services.
- Databases, real mail configuration, device credentials, SSH keys and production files stay out of the repository.
- Diagnostic logs may contain device names, public keys or network addresses; treat them as operational data and back up the data directory.

The repository only ships configuration templates without real keys. The root and module `.gitignore` files exclude runtime data, caches and distribution artifacts.

## Current limitations

1. Connections across carriers, layered NAT and strict firewalls still need case-by-case verification; no lighthouse can guarantee hole punching everywhere.
2. Self-hosted lighthouses rate-limit relayed traffic by the initiating device's public key. Official relays use the account's traffic quota.
3. TUN, routing and hosts changes need system privileges; real virtual-adapter scenarios require separate acceptance testing.
4. Unbinding a device blocks future authentication, but a running core is not forcibly disconnected.
5. Windows installer signing, full manual desktop acceptance and broader environment coverage can still improve.
6. The complete Allwinner V3s system lives on the `hardware` branch; this repository provides the armv7 node software and BusyBox service, with on-device verification pending.
7. Account activation depends on an external account service; this repository does not include that service or its deployment material.

## Credits

Gullix runs because someone published the foundations first.

**[X140J/Gullix-core](https://github.com/X140J/Gullix-core)** is where the Gullix network core began: node identity, QUIC links, lighthouse discovery and service forwarding were first designed there, and `gullix-source/Gullix-core-main` continues that line of work. Thanks to [X140J](https://github.com/X140J) and the project's contributors — their public source and reasoning turned device-to-device connectivity, service sharing and private networking into a reproducible, improvable engineering problem. This project's nomination and later revisions build on that original implementation, and the upstream copyright notices and license are preserved.

| Project | Relation to this repository |
| --- | --- |
| [X140J/Gullix-core](https://github.com/X140J/Gullix-core) | Original implementation and design source of the network core |
| [quic-go](https://github.com/quic-go/quic-go), [gRPC-Go](https://github.com/grpc/grpc-go) and others | Go networking and API dependencies, licensed per module `go.mod` / `go.sum` |
| Flutter and plugins | Client framework and desktop integration, licensed per `pubspec.lock` and the Flutter license page |

Original copyright headers and the AGPL license stay in place; some files are marked `AGPL-3.0-or-later`. The full source index is in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and the [client module notice](gullix-windows/THIRD_PARTY_NOTICES.md).

## Contributing

<a href="https://afdian.com/a/gullix">
  <img src="docs/images/sponsor-en.svg" alt="Buy us a coffee on Afdian" width="100%" height="52">
</a>

Starring the repository is the easiest way to support the project. See the [development guide](CONTRIBUTING.md) for environment, commit and code conventions. Open issues for bugs and ideas; report security problems through the private channel offered by the repository owners rather than publicly disclosing unfixed vulnerabilities.

## License

Gullix is released under the [GNU Affero General Public License v3](LICENSE); parts of the network core are AGPL-3.0-or-later.
