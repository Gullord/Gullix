package JettyNat

import (
	"context"
	"core/core_grpc"
	"core/jetty_grpc"
	"errors"
	"time"
)

const maxDiscoveryRegistrations = 2048

func (m *NatInfoManager) localDiscoveryPresence() *jetty_grpc.DiscoveryPresenceResponse {
	result := &jetty_grpc.DiscoveryPresenceResponse{}
	byKey := make(map[string]*jetty_grpc.FederatedRegistration)
	for _, peer := range append(m.GetAllConnections(), m.ipv6DiscoveryPeers()...) {
		key := peer.GetPubKey()
		if !m.currentOnlinePeer(peer) || m.Config.federationPeer(key) || peer.Addr == nil || peer.IsRelay() {
			continue
		}
		endpoint, ok := discoveryEndpoint(peer.Addr.String())
		if !ok {
			continue
		}
		entry := byKey[key]
		if entry == nil {
			if len(byKey) >= maxDiscoveryRegistrations {
				result.Truncated = true
				continue
			}
			entry = &jetty_grpc.FederatedRegistration{PublicKey: key}
			byKey[key] = entry
			result.Registrations = append(result.Registrations, entry)
		}
		entry.Endpoints = append(entry.Endpoints, endpoint.String())
	}
	return result
}

func (j *jettyControlServer) FederatedPresence(context.Context, *jetty_grpc.DiscoveryPresenceRequest) (*jetty_grpc.DiscoveryPresenceResponse, error) {
	m := GetManager()
	if m == nil || j.info == nil || !m.Config.federationPeer(j.info.GetPubKey()) || !m.currentOnlinePeer(j.info) {
		return nil, errors.New("unauthorized discovery presence request")
	}
	return m.localDiscoveryPresence(), nil
}

func (m *NatInfoManager) DiscoverySites(ctx context.Context) []*core_grpc.DiscoverySite {
	if !m.Config.Lighthouse.Serve {
		return nil
	}
	makeSite := func(key string, presence *jetty_grpc.DiscoveryPresenceResponse) *core_grpc.DiscoverySite {
		site := &core_grpc.DiscoverySite{PublicKey: key}
		if presence == nil || len(presence.Registrations) > maxDiscoveryRegistrations {
			return site
		}
		site.Healthy = true
		site.Truncated = presence.Truncated
		for _, entry := range presence.Registrations {
			if !isAutoConnPubKey(entry.GetPublicKey()) || len(entry.GetEndpoints()) > 2 {
				continue
			}
			registration := &core_grpc.DiscoveryRegistration{PublicKey: entry.GetPublicKey()}
			for _, raw := range entry.GetEndpoints() {
				if endpoint, ok := discoveryEndpoint(raw); ok {
					registration.Endpoints = append(registration.Endpoints, endpoint.String())
				}
			}
			if len(registration.Endpoints) != 0 {
				site.Registrations = append(site.Registrations, registration)
			}
		}
		return site
	}
	result := []*core_grpc.DiscoverySite{makeSite(m.Config.Key.PublicKey, m.localDiscoveryPresence())}
	key := m.Config.Lighthouse.FederationKey
	if !m.Config.federationPeer(key) {
		return result
	}
	var remote *jetty_grpc.DiscoveryPresenceResponse
	peer, _ := m.GetInfoByPubKey(key)
	if m.currentOnlinePeer(peer) {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		remote, _ = peer.grpcClient.FederatedPresence(ctx, &jetty_grpc.DiscoveryPresenceRequest{})
	}
	return append(result, makeSite(key, remote))
}
