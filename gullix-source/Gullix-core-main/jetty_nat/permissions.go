package JettyNat

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const PeerPermissionsPath = "./config/peer-permissions.json"

const (
	CapabilityTunJoin       = "tun.join"
	CapabilityForwardListen = "forward.listen"
	CapabilityForwardDial   = "forward.dial"
)

type ForwardPermissionRule struct {
	Network   string `json:"network"`
	Protocol  string `json:"protocol"`
	PortStart uint16 `json:"port_start"`
	PortEnd   uint16 `json:"port_end"`
}

type PeerPermission struct {
	TunJoin       bool                    `json:"tun_join,omitempty"`
	ForwardListen []ForwardPermissionRule `json:"forward_listen,omitempty"`
	ForwardDial   []ForwardPermissionRule `json:"forward_dial,omitempty"`
}

func LoadPeerPermissions(path string) (map[string]PeerPermission, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]PeerPermission{}, nil
		}
		return nil, err
	}
	permissions := make(map[string]PeerPermission)
	if err := json.Unmarshal(data, &permissions); err != nil {
		return nil, fmt.Errorf("读取对端权限配置失败: %w", err)
	}
	for key, permission := range permissions {
		decoded, err := hex.DecodeString(key)
		if err != nil || len(decoded) != 32 || strings.ToLower(key) != key {
			return nil, errors.New("对端权限配置包含无效公钥")
		}
		if err := validatePermissionRules(permission); err != nil {
			return nil, fmt.Errorf("对端权限配置 %s 无效: %w", key, err)
		}
	}
	return permissions, nil
}

func validatePermissionRules(permission PeerPermission) error {
	for _, rule := range append(append([]ForwardPermissionRule{}, permission.ForwardListen...), permission.ForwardDial...) {
		if _, err := normalizeForwardPermissionRule(rule); err != nil {
			return err
		}
	}
	return nil
}

func normalizeForwardPermissionRule(rule ForwardPermissionRule) (ForwardPermissionRule, error) {
	prefix, err := netip.ParsePrefix(rule.Network)
	if err != nil || !prefix.IsValid() {
		if addr, addrErr := netip.ParseAddr(rule.Network); addrErr == nil {
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		} else {
			return ForwardPermissionRule{}, errors.New("地址范围必须是 IP 或 CIDR")
		}
	}
	if rule.Protocol != "tcp" && rule.Protocol != "udp" && rule.Protocol != "any" {
		return ForwardPermissionRule{}, errors.New("协议必须是 tcp、udp 或 any")
	}
	if rule.PortStart == 0 || rule.PortEnd < rule.PortStart {
		return ForwardPermissionRule{}, errors.New("端口范围无效，允许范围为 1–65535")
	}
	return ForwardPermissionRule{
		Network: prefix.Masked().String(), Protocol: rule.Protocol,
		PortStart: rule.PortStart, PortEnd: rule.PortEnd,
	}, nil
}

func SavePeerPermissions(path string, permissions map[string]PeerPermission) error {
	data, err := json.MarshalIndent(permissions, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (a *AppConfig) SetPeerPermission(key, capability string, rule ForwardPermissionRule, remove bool) error {
	decoded, err := hex.DecodeString(key)
	if err != nil || len(decoded) != 32 {
		return errors.New("需要 64 位十六进制设备公钥")
	}
	key = strings.ToLower(key)
	if capability != CapabilityTunJoin && capability != CapabilityForwardListen && capability != CapabilityForwardDial {
		return errors.New("未知的功能权限")
	}
	if capability == CapabilityTunJoin {
		if rule != (ForwardPermissionRule{}) {
			return errors.New("TUN 权限不接受地址范围")
		}
	} else {
		rule, err = normalizeForwardPermissionRule(rule)
		if err != nil {
			return err
		}
	}

	desktopConfigMu.Lock()
	defer desktopConfigMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, trusted := a.Whitelist[key]; !trusted {
		return errors.New("只有白名单设备可以授予功能权限")
	}
	next := clonePeerPermissions(a.PeerPermissions)
	permission := next[key]
	switch capability {
	case CapabilityTunJoin:
		permission.TunJoin = !remove
	case CapabilityForwardListen:
		permission.ForwardListen = updatePermissionRules(permission.ForwardListen, rule, remove)
	case CapabilityForwardDial:
		permission.ForwardDial = updatePermissionRules(permission.ForwardDial, rule, remove)
	}
	if permissionEmpty(permission) {
		delete(next, key)
	} else {
		next[key] = permission
	}
	if err := SavePeerPermissions(PeerPermissionsPath, next); err != nil {
		return err
	}
	a.PeerPermissions = next
	return nil
}

func (a *AppConfig) IsWhitelisted(key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	_, ok := a.Whitelist[key]
	return ok
}

func (a *AppConfig) PeerPermissionSnapshot(key string) PeerPermission {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return clonePeerPermission(a.PeerPermissions[key])
}

func (a *AppConfig) PeerPermissionList() map[string]PeerPermission {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return clonePeerPermissions(a.PeerPermissions)
}

func (a *AppConfig) AllowsTunJoin(key string) bool {
	if !a.IsWhitelisted(key) {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.PeerPermissions[key].TunJoin
}

func (a *AppConfig) AllowsForward(key, capability, endpoint, protocol string) bool {
	if !a.IsWhitelisted(key) {
		return false
	}
	addr, err := netip.ParseAddrPort(endpoint)
	if err != nil || addr.Port() == 0 {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	permission := a.PeerPermissions[key]
	var rules []ForwardPermissionRule
	switch capability {
	case CapabilityForwardListen:
		rules = permission.ForwardListen
	case CapabilityForwardDial:
		rules = permission.ForwardDial
	default:
		return false
	}
	for _, rule := range rules {
		prefix, err := netip.ParsePrefix(rule.Network)
		if err == nil && prefix.Contains(addr.Addr()) &&
			(rule.Protocol == "any" || rule.Protocol == protocol) &&
			uint16(addr.Port()) >= rule.PortStart && uint16(addr.Port()) <= rule.PortEnd {
			return true
		}
	}
	return false
}

func updatePermissionRules(rules []ForwardPermissionRule, rule ForwardPermissionRule, remove bool) []ForwardPermissionRule {
	next := make([]ForwardPermissionRule, 0, len(rules)+1)
	for _, existing := range rules {
		if existing != rule {
			next = append(next, existing)
		}
	}
	if !remove {
		next = append(next, rule)
	}
	sort.Slice(next, func(i, j int) bool {
		if next[i].Network != next[j].Network {
			return next[i].Network < next[j].Network
		}
		if next[i].Protocol != next[j].Protocol {
			return next[i].Protocol < next[j].Protocol
		}
		if next[i].PortStart != next[j].PortStart {
			return next[i].PortStart < next[j].PortStart
		}
		return next[i].PortEnd < next[j].PortEnd
	})
	return next
}

func clonePeerPermission(permission PeerPermission) PeerPermission {
	permission.ForwardListen = append([]ForwardPermissionRule(nil), permission.ForwardListen...)
	permission.ForwardDial = append([]ForwardPermissionRule(nil), permission.ForwardDial...)
	return permission
}

func clonePeerPermissions(permissions map[string]PeerPermission) map[string]PeerPermission {
	copy := make(map[string]PeerPermission, len(permissions))
	for key, permission := range permissions {
		copy[key] = clonePeerPermission(permission)
	}
	return copy
}

func permissionEmpty(permission PeerPermission) bool {
	return !permission.TunJoin && len(permission.ForwardListen) == 0 && len(permission.ForwardDial) == 0
}

func (info *Info) authorizeRemoteForwardListen(rAddr, protocol string) error {
	if info == nil || !info.peerAuthorized() {
		return errors.New("对端身份尚未准入")
	}
	cfg := NatInfoMgr.GetConfig()
	if cfg == nil || !cfg.AllowsForward(info.GetPubKey(), CapabilityForwardListen, rAddr, protocol) {
		return errors.New("对端未获准在此地址和端口监听")
	}
	return nil
}

const maxRemoteForwardsPerPeer = 32

func (info *Info) StartRemoteForward(forward *Forward) error {
	if info == nil || forward == nil || !forward.Master {
		return errors.New("无效的对端转发请求")
	}
	if (forward.Info.Proto != "tcp" && forward.Info.Proto != "udp") || !IsValidIPPort(forward.Info.LAddr) || forward.Name == "" {
		return errors.New("对端转发参数无效")
	}
	listenAddress, err := netip.ParseAddrPort(forward.Info.RAddr)
	if err != nil || listenAddress.Port() == 0 {
		return errors.New("对端监听地址或端口无效")
	}
	if err := info.authorizeRemoteForwardListen(forward.Info.RAddr, forward.Info.Proto); err != nil {
		return err
	}
	info.remoteForwardMu.Lock()
	defer info.remoteForwardMu.Unlock()
	active := 0
	for _, current := range info.snapshotForwards() {
		if current.Master {
			active++
		}
	}
	if active >= maxRemoteForwardsPerPeer {
		return errors.New("此对端的运行时转发数量已达上限")
	}
	return info.StartForward(forward)
}

func (info *Info) authorizeRemoteForwardDial(lAddr, protocol string) error {
	if info == nil || !info.peerAuthorized() {
		return errors.New("对端身份尚未准入")
	}
	cfg := NatInfoMgr.GetConfig()
	if cfg == nil || !cfg.AllowsForward(info.GetPubKey(), CapabilityForwardDial, lAddr, protocol) {
		return errors.New("对端未获准连接此地址和端口")
	}
	return nil
}

func (a *AppConfig) EnforcePeerPermissions(key string) {
	if NatInfoMgr == nil || NatInfoMgr.Config == nil {
		return
	}
	permission := a.PeerPermissionSnapshot(key)
	if peer, ok := NatInfoMgr.GetInfoByPubKey(key); ok && peer != nil {
		if !permission.TunJoin {
			peer.mu.Lock()
			tun := peer.tun
			peer.mu.Unlock()
			if tun != nil && tun.cancel != nil {
				tun.cancel()
			}
		}
		for _, forward := range peer.snapshotForwards() {
			capability, endpoint := CapabilityForwardDial, forward.Info.LAddr
			if forward.Master {
				capability, endpoint = CapabilityForwardListen, forward.Info.RAddr
			}
			if !a.AllowsForward(key, capability, endpoint, forward.Info.Proto) {
				forward.Stop()
			}
		}
	}
}
