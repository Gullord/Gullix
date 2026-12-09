package JettyNat

import (
	"context"
	"core/jetty_grpc"
	"core/relaypolicy"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	ep, ok := discoveryEndpoint(endpoint)
	if !ok || !relaypolicy.PublicEndpoint(ep.Addr()) {
		return nil, err
	}
	reply, federationErr := m.discoverInFederation(ctx, r.FormPubkey, r.ToPubKey, ep.String())
	if federationErr != nil && (status.Code(federationErr) == codes.NotFound || status.Code(err) == codes.Unavailable) {
		return nil, err
	}
	return reply, federationErr
}

func (m *NatInfoManager) discoverInFederation(ctx context.Context, source, target, endpoint string) (*jetty_grpc.JettyPubConnectRespown, error) {
	var peers []*Info
	for _, site := range m.Config.federationSites() {
		peer, _ := m.GetInfoByPubKey(site.PublicKey)
		if m.currentOnlinePeer(peer) {
			peers = append(peers, peer)
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	replies := make(chan *jetty_grpc.JettyPubConnectRespown, 1)
	failures := make(chan error, len(peers))
	request := &jetty_grpc.FederatedDiscoveryRequest{SourceKey: source, TargetKey: target, SourceEndpoint: endpoint}
	const parallelLookups = 32
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(parallelLookups, len(peers)) {
		wg.Go(func() {
			for ctx.Err() == nil {
				i := next.Add(1) - 1
				if i >= int64(len(peers)) {
					return
				}
				call, stop := context.WithTimeout(ctx, 1500*time.Millisecond)
				reply, err := peers[i].grpcClient.FederatedDiscover(call, request)
				stop()
				if err == nil {
					if addr, ok := discoveryEndpoint(reply.GetAddr()); ok && relaypolicy.PublicEndpoint(addr.Addr()) {
						select {
						case replies <- reply:
						default:
						}
						return
					}
					err = status.Error(codes.Unavailable, "联邦灯塔返回了无效的目标地址")
				}
				if !discoveryTargetMissing(err) {
					failures <- err
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(replies)
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case reply := <-replies:
		if reply != nil {
			return reply, nil
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if len(failures) > 0 {
		return nil, <-failures
	}
	return nil, status.Error(codes.NotFound, "目标未接入已查询的联邦灯塔")
}

func discoveryTargetMissing(err error) bool {
	if status.Code(err) == codes.NotFound {
		return true
	}
	// Earlier discovery servers use plain errors for these replies.
	message := status.Convert(err).Message()
	return message == "目标未接入此灯塔"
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

// The discovery role can exchange only the restricted relay RPCs when the
// trusted directory explicitly grants that role. Ordinary service RPCs stay blocked.
func (a *AppConfig) isManagedRelayPeer(key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return strings.HasPrefix(a.Whitelist[key], relaypolicy.ManagedRelayLabel)
}

func (a *AppConfig) isCommunityLighthouse(key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return strings.HasPrefix(a.Whitelist[key], relaypolicy.CommunityRelayLabel)
}
