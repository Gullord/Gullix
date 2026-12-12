#!/bin/sh
set -eu

usage() {
  printf '%s\n' 'Usage: sudo sh install.sh --community --address HOST:UDP_PORT [--name NAME]' \
    '       [--owner-key DEVICE_PUBLIC_KEY ... | --clear-owner-keys] [--listen-port PORT] [--private] [--bind]' \
    'Run without options to install or upgrade an operator-managed lighthouse.'
}

mode=operator
address=
owners=
replace_owners=false
registry=${GULLIX_LIGHTHOUSE_REGISTRY:-https://2t2t.top}
management=${GULLIX_LIGHTHOUSE_MANAGEMENT:-$registry}
bind=false
port=${GULLIX_LIGHTHOUSE_PORT:-}
name=${GULLIX_LIGHTHOUSE_NAME:-Gullix-Lighthouse}
case ${1:-} in
  --help) usage; exit 0 ;;
  --community)
    mode=community
    shift
    while [ "$#" -gt 0 ]; do
      case $1 in
        --private) registry=; shift; continue ;;
        --bind) bind=true; shift; continue ;;
        --clear-owner-keys) owners=; replace_owners=true; shift; continue ;;
      esac
      [ "$#" -ge 2 ] || { usage >&2; exit 2; }
      case $1 in
        --address) address=$2 ;;
        --name) name=$2 ;;
        --listen-port) port=$2 ;;
        --owner-key)
          owners=${owners:+$owners,}$2
          replace_owners=true
          ;;
        *) usage >&2; exit 2 ;;
      esac
      shift 2
    done
    [ -n "$address" ] || { usage >&2; exit 2; }
    ;;
  '') ;;
  *) usage >&2; exit 2 ;;
esac

[ "$(id -u)" -eq 0 ] || { echo 'Run as root.' >&2; exit 1; }
for tool in python3 systemctl install runuser; do
  command -v "$tool" >/dev/null || { printf 'Missing command %s\n' "$tool" >&2; exit 1; }
done
bundle=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
for file in gullix-core gullix-init gullix-lighthouse.service; do
  [ -f "$bundle/$file" ] || { printf 'Missing %s in the lighthouse bundle\n' "$file" >&2; exit 1; }
done

state=/var/lib/gullix-lighthouse
program=/opt/gullix-lighthouse
if ! id gullix-lighthouse >/dev/null 2>&1; then
  useradd --system --home-dir "$state" --shell /usr/sbin/nologin gullix-lighthouse
fi
install -d -m 0755 "$program/releases"
release=$program/releases/$(date -u +%Y%m%dT%H%M%SZ)-$$
install -d -m 0755 "$release"
install -m 0755 "$bundle/gullix-core" "$release/gullix-core"
install -m 0755 "$bundle/gullix-init" "$release/gullix-init"
install -d -o gullix-lighthouse -g gullix-lighthouse -m 0700 "$state"
config=$state/config/core.ini
fresh=false
if [ ! -f "$config" ]; then
  fresh=true
  runuser -u gullix-lighthouse -- "$release/gullix-init" --dir "$state" --name "$name"
fi

previous=$(readlink "$program/current" || true)
backup=$release/previous.ini
bind_token=$release/bind-code
if [ "$fresh" = false ] && [ "$mode" = community ]; then
  install -m 0600 "$config" "$backup"
fi
trap 'rm -f -- "$backup" "$bind_token" "$state/config/.lighthouse-bind-code-$$" "$program/.current-$$"' EXIT

if [ "$bind" = true ]; then
  (umask 077; python3 - "$config" > "$bind_token" <<'PY'
import configparser
import getpass
import re
import sys

cfg = configparser.ConfigParser(interpolation=None)
cfg.read(sys.argv[1], encoding='utf-8')
with open('/dev/tty', 'w') as tty:
    print('Lighthouse public key:', cfg['KeyConfig']['PublicKey'], file=tty)
    code = getpass.getpass('Lighthouse binding code: ', stream=tty).strip()
if not re.fullmatch(r'[a-f0-9]{64}', code):
    sys.exit('Invalid binding code.')
print(code)
PY
  )
fi

if [ "$fresh" = true ] || [ "$mode" = community ]; then
  runuser -u gullix-lighthouse -- python3 - "$config" "$mode" "$name" "$address" "$port" "$registry" "$owners" "$replace_owners" "$bind" "$management" <<'PY'
import configparser
import ipaddress
import os
import re
import sys
import tempfile
from pathlib import Path
from urllib.parse import urlsplit

file, mode, name, address, listen, registry, owners, replace_owners, bind, management = sys.argv[1:]
path = Path(file)
cfg = configparser.ConfigParser(interpolation=None)
cfg.optionxform = str
with path.open(encoding='utf-8') as stream:
    cfg.read_file(stream)
light = cfg['LighthouseConfig']
if mode == 'community':
    if light.getboolean('ManagedRelay', False) or light.get('RegistryTokenFile') or light.get('FederationKey'):
        sys.exit('This identity belongs to an operator-managed lighthouse.')
    if name != name.strip() or not name or name == 'null' or len(name.encode()) > 192 or re.search(r'[|=\r\n\x00]', name):
        sys.exit('Invalid lighthouse name.')
    host, separator, advertised_port = address.rpartition(':')
    try:
        if host.startswith('[') and host.endswith(']'):
            ipaddress.IPv6Address(host[1:-1])
        elif not re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9.-]{0,252}', host):
            raise ValueError()
        if not separator or not advertised_port.isascii() or not advertised_port.isdecimal() or not 1 <= int(advertised_port) <= 65535:
            raise ValueError()
    except ValueError:
        sys.exit('Use HOST:UDP_PORT or [IPv6]:UDP_PORT for --address.')
    if registry:
        url = urlsplit(registry)
        if url.scheme != 'https' or not url.hostname or url.username or url.password or url.path not in ('', '/') or url.query or url.fragment:
            sys.exit('The public lighthouse directory must be an HTTPS origin.')
    listen = listen or advertised_port
    if replace_owners == 'true':
        if (path.parent / 'lighthouse-policy.json').exists():
            sys.exit('Manage relay exemptions from the website for this lighthouse.')
        keys = [key.strip().lower() for key in owners.split(',')] if owners else []
        if len(keys) > 16 or any(not re.fullmatch(r'[a-f0-9]{64}', key) for key in keys):
            sys.exit('Provide up to 16 Ed25519 device public keys, each 64 hexadecimal characters.')
        light['RelayOwnerKeys'] = ','.join(dict.fromkeys(keys))
    light['ManagedRelay'] = 'false'
    light['CommunityRelay'] = 'true'
    light['CommunityAddress'] = address if registry else ''
    light['RegistryURL'] = registry
    if bind == 'true':
        url = urlsplit(management)
        if url.scheme != 'https' or not url.hostname or url.username or url.password or url.path not in ('', '/') or url.query or url.fragment:
            sys.exit('The lighthouse management website must be an HTTPS origin.')
        if light.get('ManagementURL', '').rstrip('/') not in ('', management.rstrip('/')):
            sys.exit('This lighthouse is already configured for another management website.')
        light['ManagementURL'] = management.rstrip('/')
    if light.get('ManagementURL'):
        light['ManagementAddress'] = address
else:
    listen = listen or '5504'
if not listen.isascii() or not listen.isdecimal() or not 1 <= int(listen) <= 65535:
    sys.exit('Invalid UDP listening port.')
cfg['CommonConfig']['name'] = name
cfg['CommonConfig']['listenPort'] = str(int(listen))
cfg['CommonConfig']['CoreGRPCAddr'] = '127.0.0.1:9054'
cfg['CommonConfig']['WhiteListMode'] = 'false'
light['Serve'] = 'true'
light['AutoConnect'] = 'false'
light['Addr'] = ''
cfg['ForwardConfig']['On'] = 'false'
cfg['TunConfig']['On'] = 'false'
with tempfile.NamedTemporaryFile(mode='w', encoding='utf-8', dir=path.parent, delete=False) as stream:
    cfg.write(stream)
os.replace(stream.name, path)
PY
fi

install -m 0644 "$bundle/gullix-lighthouse.service" /etc/systemd/system/gullix-lighthouse.service
ln -s "$release" "$program/.current-$$"
mv -Tf -- "$program/.current-$$" "$program/current"
systemctl daemon-reload
systemctl enable gullix-lighthouse
if ! systemctl restart gullix-lighthouse || ! (sleep 2 && systemctl is-active --quiet gullix-lighthouse); then
  if [ -n "$previous" ]; then
    if [ -f "$backup" ]; then
      install -o gullix-lighthouse -g gullix-lighthouse -m 0600 "$backup" "$config"
    fi
    ln -s "$previous" "$program/.current-$$"
    mv -Tf -- "$program/.current-$$" "$program/current"
    systemctl restart gullix-lighthouse || true
  fi
  echo 'Lighthouse did not start. Check journalctl -u gullix-lighthouse.' >&2
  exit 1
fi
if [ "$bind" = true ]; then
  install -o gullix-lighthouse -g gullix-lighthouse -m 0600 "$bind_token" "$state/config/.lighthouse-bind-code-$$"
  mv -Tf -- "$state/config/.lighthouse-bind-code-$$" "$state/config/lighthouse-bind-code"
  printf '%s\n' 'Binding code queued. Check My Lighthouses or journalctl -u gullix-lighthouse.'
fi
printf '%s\n' 'Lighthouse started. Allow inbound UDP in the host firewall and cloud security group.'
python3 - "$config" "$address" <<'PY'
import configparser
import sys

cfg = configparser.ConfigParser(interpolation=None)
cfg.read(sys.argv[1], encoding='utf-8')
print('Name:', cfg['CommonConfig']['name'])
if sys.argv[2]:
    print('Address:', sys.argv[2])
print('Public key:', cfg['KeyConfig']['PublicKey'])
print('UDP listening port:', cfg['CommonConfig']['listenPort'])
if cfg['LighthouseConfig'].get('CommunityAddress'):
    print('New public lighthouses require administrator approval before joining the relay pool.')
    print('Please email the name, public UDP address and lighthouse public key above to admin@2t2t.top.')
    print('Check journalctl -u gullix-lighthouse for public directory enrollment status.')
PY
