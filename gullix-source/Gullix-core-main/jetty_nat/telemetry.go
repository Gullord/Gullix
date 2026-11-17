package JettyNat

import "core/telemetry"

func (m *NatInfoManager) ConnectionSnapshot() telemetry.Snapshot {
	result := telemetry.Snapshot{Connections: []telemetry.Connection{}, Forwards: []telemetry.Forward{}}
	for _, info := range m.GetAllConnectionsOrderByName() {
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
		if master != nil {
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
