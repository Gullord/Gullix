package JettyNat

import (
	"context"
	"core/jetty_grpc"
	"errors"
	"strings"
	"time"
)

func (j *jettyControlServer) isRegistered() bool {
	if j.info == nil {
		return false
	}
	return NatInfoMgr.currentOnlinePeer(j.info)
}

// Public lighthouses answer only for directly registered peers. Never propagate
// an untrusted address or an arbitrary request through other users.
func (j *jettyControlServer) lighthouseDiscover(ctx context.Context, r *jetty_grpc.JettyPubConnectRequest) (*jetty_grpc.JettyPubConnectRespown, error) {
	if !j.isRegistered() || r == nil || len(r.UUID) == 0 || len(r.UUID) > 128 || !isAutoConnPubKey(r.ToPubKey) || r.FormPubkey != j.info.GetPubKey() {
		return nil, errors.New("无效的灯塔发现请求")
	}
	if !j.info.allowDiscovery() {
		return nil, errors.New("发现请求过于频繁")
	}
	m := NatInfoMgr
	if m.Config.federationPeer(j.info.GetPubKey()) || j.info.Addr == nil || r.ToPubKey == r.FormPubkey {
		return nil, errors.New("无效的设备发现请求")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	endpoint := j.info.Addr.String()
	out, err := m.forwardDiscovery(ctx, r.FormPubkey, r.ToPubKey, endpoint)
	if err == nil {
		return out, nil
	}
	other, _ := m.GetInfoByPubKey(m.Config.Lighthouse.FederationKey)
	if !m.Config.federationPeer(m.Config.Lighthouse.FederationKey) || !m.currentOnlinePeer(other) {
		return nil, err
	}
	return other.grpcClient.FederatedDiscover(ctx, &jetty_grpc.FederatedDiscoveryRequest{
		SourceKey: r.FormPubkey, TargetKey: r.ToPubKey, SourceEndpoint: endpoint,
	})
}
func (info *Info) allowDiscovery() bool {
	info.mu.Lock()
	defer info.mu.Unlock()
	now := time.Now()
	if now.Sub(info.discoveryWindow) > time.Minute {
		info.discoveryWindow = now
		info.discoveryCount = 0
	}
	info.discoveryCount++
	return info.discoveryCount <= 60
}

// The whitelist label reserves an explicit, least-privilege role. This can only
// reduce permissions; it never grants access to a previously untrusted key.
func (a *AppConfig) IsDiscoveryPeer(key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return strings.HasPrefix(a.Whitelist[key], "@lighthouse:")
}
func (j *jettyControlServer) discoveryOnly() bool {
	return NatInfoMgr.Config.Lighthouse.Serve || (j.info != nil && NatInfoMgr.Config.IsDiscoveryPeer(j.info.GetPubKey()))
}
