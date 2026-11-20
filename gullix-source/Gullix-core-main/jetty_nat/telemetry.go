package JettyNat

import (
	"core/telemetry"
)

func (m *NatInfoManager) ConnectionSnapshot() telemetry.Snapshot {
	result := telemetry.Snapshot{Connections: []telemetry.Connection{}, Forwards: []telemetry.Forward{}}
	diagnostic := m.GetNetworkDiagnostic()
	if !diagnostic.CheckedAt.IsZero() {
		result.NAT = &telemetry.NAT{State: diagnostic.State, Mapping: diagnostic.Mapping, Filtering: diagnostic.Filtering, Endpoint: diagnostic.MappedAddr, CheckedAt: diagnostic.CheckedAt.Unix()}
	}
	for _, info := range m.GetAllConnectionsOrderByName() {
		if m.Config != nil && m.Config.IsDiscoveryPeer(info.GetPubKey()) {
			continue
		}
		info.mu.Lock()
		if info.Status != "Online" {
			info.mu.Unlock()
			continue
		}
		item := telemetry.Connection{PeerKey: info.PublicKey, Method: "quic-inbound"}
		if info.Mod == 1 {
			item.Method = "quic-direct"
		}
		if info.Mod == 2 {
			item.Method = "quic-hole-punch"
		}
		if info.isRelay {
			item.Method, item.ViaKey = "quic-relay", info.relayPubKey
		}
		master := info.master
		if info.Addr != nil {
			item.Remote = info.Addr.String()
		}
		if info.quic.Conn != nil {
			item.Local = info.quic.Conn.LocalAddr().String()
		}
		if info.tun != nil && info.tun.ctx.Err() == nil {
			item.Tunnel = info.tun.tunAddr
		}
		info.mu.Unlock()
		if master != nil && item.ViaKey == "" {
			item.ViaKey = master.GetPubKey()
		}
		if len(result.Connections) < 24 {
			result.Connections = append(result.Connections, item)
		} else {
			result.Truncated = true
		}
	}
	for _, forward := range m.GetAllOnForWardServers() {
		if len(result.Forwards) >= 24 {
			result.Truncated = true
			break
		}
		dto := forward.ToDTO()
		result.Forwards = append(result.Forwards, telemetry.Forward{PeerKey: dto.TargetPublicKey, Protocol: dto.Proto, Local: dto.LAddr, Remote: dto.RAddr})
	}
	return result
}
