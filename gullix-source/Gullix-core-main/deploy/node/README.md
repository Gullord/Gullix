# Gullix Linux node 0.5.0

This is a headless network core, initializer and terminal interface, not the
Windows desktop application. The archive targets the architecture in its name.
Create an identity in a private, persistent directory before starting the core:

```sh
mkdir -p "$HOME/.local/share/gullix/logs"
chmod 700 "$HOME/.local/share/gullix"
./gullix-init --dir "$HOME/.local/share/gullix" --name MyNode
./gullix-core --data-dir "$HOME/.local/share/gullix" --no-pause
```

The local control endpoint listens on loopback. Run `gullix-tui` from the data
directory in another terminal. Preserve the entire data directory across upgrades:
it contains the private device identity, local control key, and configuration.
An account can be activated with `gullix-init --dir DIR --account activate`;
the activation key is read from standard input. Do not expose the control port.

The armv7 archive also includes `install-v3s.sh` for the Gullix V3s Buildroot
BusyBox system. Run `sh install-v3s.sh` as root. It preserves `/var/lib/gullix`
and installs an init script; create the identity when prompted. The current V3s
kernel configuration does not enable TUN, so leave TunConfig.On disabled.
This software has not been validated on physical V3s hardware.

The dedicated V3s distribution is also available as an opkg package for
`v3s_armv7_glibc`. Install with `opkg install ./gullix-v3s_0.5.0_v3s_armv7_glibc.ipk`.
Create the identity only on first installation, then start `/etc/init.d/S95gullix`.
The package preserves `/var/lib/gullix` across upgrades and removals.
