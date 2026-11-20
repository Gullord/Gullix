package JettyNat

import "time"

func (m *NatInfoManager) GetNetworkDiagnostic() NetworkDiagnostic {
	m.networkMu.RLock()
	defer m.networkMu.RUnlock()
	return m.networkDiagnostic
}

func (m *NatInfoManager) setNetworkDiagnostic(value NetworkDiagnostic) {
	m.networkMu.Lock()
	defer m.networkMu.Unlock()
	m.networkDiagnostic = value
}

func (info *Info) IsRelay() bool {
	info.mu.Lock()
	defer info.mu.Unlock()
	return info.isRelay
}

func (info *Info) setRelayForward(id string, forward *relayForward) {
	info.mu.Lock()
	defer info.mu.Unlock()
	if info.relayForwards == nil {
		info.relayForwards = make(map[string]*relayForward)
	}
	info.relayForwards[id] = forward
}

func (info *Info) getRelayForward(id string) (*relayForward, bool) {
	info.mu.Lock()
	defer info.mu.Unlock()
	forward, ok := info.relayForwards[id]
	return forward, ok
}

func formatRTT(rtt time.Duration) string {
	if rtt <= 0 {
		return ""
	}
	return rtt.Round(time.Millisecond).String()
}
