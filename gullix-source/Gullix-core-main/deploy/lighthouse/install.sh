#!/bin/sh
# Private/operator distribution. Place gullix-core and gullix-init next to this file.
set -eu
[ "$(id -u)" -eq 0 ] || { echo 'Run as root.' >&2; exit 1; }
bundle=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
port=${GULLIX_LIGHTHOUSE_PORT:-5504}
name=${GULLIX_LIGHTHOUSE_NAME:-Gullix-Lighthouse}
if ! id gullix-lighthouse >/dev/null 2>&1; then useradd --system --home-dir /var/lib/gullix-lighthouse --shell /usr/sbin/nologin gullix-lighthouse; fi
install -d -m 0755 /opt/gullix-lighthouse/releases
release=/opt/gullix-lighthouse/releases/$(date -u +%Y%m%dT%H%M%SZ)-$$
install -d -m 0755 "$release"
install -m 0755 "$bundle/gullix-core" "$release/gullix-core"
install -m 0755 "$bundle/gullix-init" "$release/gullix-init"
install -d -o gullix-lighthouse -g gullix-lighthouse -m 0700 /var/lib/gullix-lighthouse
if [ ! -f /var/lib/gullix-lighthouse/config/core.ini ]; then
  runuser -u gullix-lighthouse -- "$release/gullix-init" --dir /var/lib/gullix-lighthouse --name "$name"
  GULLIX_LIGHTHOUSE_PORT="$port" python3 - <<'PY'
import configparser,os
from pathlib import Path
p=Path('/var/lib/gullix-lighthouse/config/core.ini')
c=configparser.ConfigParser(interpolation=None);c.optionxform=str;c.read(p)
port=int(os.environ['GULLIX_LIGHTHOUSE_PORT']);assert 1<=port<=65535
c['CommonConfig']['listenPort']=str(port)
c['CommonConfig']['CoreGRPCAddr']='127.0.0.1:9054'
c['CommonConfig']['WhiteListMode']='false'
c['LighthouseConfig']['Serve']='true'
c['LighthouseConfig']['AutoConnect']='false'
c['LighthouseConfig']['Addr']=''
c['ForwardConfig']['On']='false';c['TunConfig']['On']='false'
with p.open('w') as f:c.write(f)
PY
fi
install -m 0644 "$bundle/gullix-lighthouse.service" /etc/systemd/system/gullix-lighthouse.service
ln -sfn "$release" /opt/gullix-lighthouse/current
systemctl daemon-reload
systemctl enable --now gullix-lighthouse
systemctl restart gullix-lighthouse
printf '%s\n' 'Lighthouse installed. Permit inbound UDP in the host firewall AND cloud security group.'
# Export only the public identity for client pinning. Never print the config file.
python3 - <<'PY'
import configparser
c=configparser.ConfigParser(interpolation=None);c.read('/var/lib/gullix-lighthouse/config/core.ini')
print('Public key:',c['KeyConfig']['PublicKey'])
print('UDP port:',c['CommonConfig']['listenPort'])
PY
