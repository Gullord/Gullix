package JettyNat

import (
	"context"
	"errors"
	"net"
	"slices"
	"sort"
	"strconv"
	"time"
)

// Keep the IPv4 registration alive while an opt-in client adds an independent,
// authenticated IPv6 registration for the same public key.
func (m *NatInfoManager) isIPv6Discovery(info *Info) bool {
	if info.Addr == nil || info.IsRelay() {
		return false
	}
	endpoint, ok := discoveryEndpoint(info.Addr.String())
	if !ok || !endpoint.Addr().Is6() {
		return false
	}
	if m.Config.Lighthouse.Serve {
		return !m.Config.federationPeer(info.GetPubKey()) && info.preferIPv6
	}
	return m.Config.PreferIPv6() && m.Config.IsDiscoveryPeer(info.GetPubKey())
}

func (m *NatInfoManager) setIPv6Peer(info *Info) {
	key := info.GetPubKey()
	m.mu.Lock()
	if m.ipv6Peers == nil {
		m.ipv6Peers = make(map[string]*Info)
	}
	old := m.ipv6Peers[key]
	m.ipv6Peers[key] = info
	m.mu.Unlock()
	if old != nil && old != info {
		_ = old.Close()
	}
	context.AfterFunc(info.ctx, func() {
		m.mu.Lock()
		if m.ipv6Peers[key] == info {
			delete(m.ipv6Peers, key)
		}
		m.mu.Unlock()
	})
}

func (m *NatInfoManager) ipv6Peer(key string) *Info {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ipv6Peers[key]
}

func (m *NatInfoManager) ipv6DiscoveryPeers() []*Info {
	m.mu.Lock()
	defer m.mu.Unlock()
	peers := make([]*Info, 0, len(m.ipv6Peers))
	for _, peer := range m.ipv6Peers {
		peers = append(peers, peer)
	}
	return peers
}

func (m *NatInfoManager) DisconnectLighthouse(key string) error {
	var err error
	if peer, ok := m.GetInfoByPubKey(key); ok && m.currentOnlinePeer(peer) {
		err = peer.Close()
	}
	if peer := m.ipv6Peer(key); m.currentOnlinePeer(peer) {
		err = errors.Join(err, peer.Close())
	}
	return err
}

func (m *NatInfoManager) ConnectLighthouse(ctx context.Context, address, key string) error {
	if !m.Config.IsDiscoveryPeer(key) {
		return errors.New("灯塔公钥未授权")
	}
	host, textPort, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	port, err := strconv.Atoi(textPort)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("灯塔端口无效")
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return err
	}
	// Keep IPv4 working when available, while supporting IPv6-only lighthouses.
	sort.SliceStable(addrs, func(i, j int) bool { return addrs[i].IP.To4() != nil && addrs[j].IP.To4() == nil })
	primary, _ := m.GetInfoByPubKey(key)
	secondary := m.ipv6Peer(key)
	preferV6 := m.Config.PreferIPv6()
	var ipv4, ipv6 bool
	for _, peer := range []*Info{primary, secondary} {
		if !m.currentOnlinePeer(peer) {
			continue
		}
		endpoint, ok := peer.Addr.(*net.UDPAddr)
		if !ok {
			continue
		}
		v6 := endpoint.IP.To4() == nil
		if endpoint.Port == port && slices.ContainsFunc(addrs, func(addr net.IPAddr) bool {
			return addr.IP.Equal(endpoint.IP) && addr.Zone == endpoint.Zone
		}) {
			if v6 {
				ipv6 = true
			} else {
				ipv4 = true
			}
			continue
		}
		// Separate IPv4 and IPv6 registrations can be configured independently.
		if slices.ContainsFunc(addrs, func(addr net.IPAddr) bool { return (addr.IP.To4() == nil) == v6 }) {
			if err := peer.Close(); err != nil {
				return err
			}
		}
	}
	var last error
	for _, item := range addrs {
		v6 := item.IP.To4() == nil
		if (v6 && (ipv6 || !preferV6 && ipv4)) || (!v6 && ipv4) {
			continue
		}
		deadline := 4 * time.Second
		if !v6 {
			deadline = 9 * time.Second
		}
		attempt, cancel := context.WithTimeout(ctx, deadline)
		_, last = m.dialPeer(attempt, &net.UDPAddr{IP: item.IP, Port: port, Zone: item.Zone}, nil, key)
		cancel()
		if last == nil {
			if v6 {
				ipv6 = true
			} else {
				ipv4 = true
			}
		}
	}
	if ipv4 || ipv6 {
		return nil
	}
	if last != nil {
		return last
	}
	return errors.New("没有可用的灯塔地址")
}
