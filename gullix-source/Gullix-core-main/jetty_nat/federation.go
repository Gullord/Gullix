package JettyNat

import (
	"context"
	"core/jetty_grpc"
	"errors"
	"net"
	"net/netip"
	"os"
	"strconv"
	"time"

	"gopkg.in/ini.v1"
)

func (a *AppConfig) PreferIPv6() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Network.PreferIPv6
}

func (m *NatInfoManager) SetPreferIPv6(on bool) error {
	desktopConfigMu.Lock()
	defer desktopConfigMu.Unlock()
	cfg, err := ini.Load(ConfigPath)
	if err != nil {
		return err
	}
	cfg.Section("NetworkConfig").Key("PreferIPv6").SetValue(strconv.FormatBool(on))
	file, err := os.CreateTemp("config", ".ipv6-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = cfg.WriteTo(file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(file.Name(), ConfigPath); err != nil {
		return err
	}
	m.Config.mu.Lock()
	m.Config.Network.PreferIPv6 = on
	m.Config.mu.Unlock()
	return nil
}

func (a *AppConfig) federationPeer(key string) bool {
	return a.Lighthouse.Serve && isAutoConnPubKey(key) && key == a.Lighthouse.FederationKey
}

func (m *NatInfoManager) startFederation(cfg LighthouseConfig) {
	if cfg.FederationAddr == "" || !m.Config.federationPeer(cfg.FederationKey) {
		return
	}
	go func() {
		timer := time.NewTicker(12 * time.Second)
		defer timer.Stop()
		for {
			peer, _ := m.GetInfoByPubKey(cfg.FederationKey)
			if !m.currentOnlinePeer(peer) {
				ctx, cancel := context.WithTimeout(m.Ctx, 12*time.Second)
				addr, err := net.ResolveUDPAddr("udp", cfg.FederationAddr)
				if err == nil {
					_, _ = m.dialPeer(ctx, addr, nil, cfg.FederationKey)
				}
				cancel()
			}
			select {
			case <-m.Ctx.Done():
				return
			case <-timer.C:
			}
		}
	}()
}

func discoveryEndpoint(value string) (netip.AddrPort, bool) {
	ep, err := netip.ParseAddrPort(value)
	if err != nil || ep.Port() == 0 || ep.Addr().Zone() != "" {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(ep.Addr().Unmap(), ep.Port()), true
}

func (m *NatInfoManager) forwardDiscovery(ctx context.Context, source, target, endpoint string) (*jetty_grpc.JettyPubConnectRespown, error) {
	sourceAddr, validSource := discoveryEndpoint(endpoint)
	if !validSource {
		return nil, errors.New("设备端点无效")
	}
	candidate, _ := m.GetInfoByPubKey(target)
	if sourceAddr.Addr().Is6() {
		candidate = m.ipv6Peer(target)
	}
	if !m.currentOnlinePeer(candidate) || m.Config.federationPeer(target) || candidate.IsRelay() || candidate.Addr == nil {
		return nil, errors.New("目标未接入此灯塔")
	}
	targetAddr, validTarget := discoveryEndpoint(candidate.Addr.String())
	if !validTarget {
		return nil, errors.New("设备端点无效")
	}
	if sourceAddr.Addr().Is6() != targetAddr.Addr().Is6() {
		return nil, errors.New("设备地址族不同")
	}
	if targetAddr.Addr().Is6() && !candidate.preferIPv6 {
		return nil, errors.New("目标未启用 IPv6 优先")
	}
	_, err := candidate.grpcClient.JettyConnectIncoming(ctx, &jetty_grpc.JettyConnectIncomingRequest{
		TargetName: source, Addr: sourceAddr.String(), Time: time.Now().UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return nil, err
	}
	return &jetty_grpc.JettyPubConnectRespown{Addr: targetAddr.String()}, nil
}

func (j *jettyControlServer) FederatedDiscover(ctx context.Context, request *jetty_grpc.FederatedDiscoveryRequest) (*jetty_grpc.JettyPubConnectRespown, error) {
	m := GetManager()
	if m == nil || j.info == nil || !m.Config.federationPeer(j.info.GetPubKey()) || !m.currentOnlinePeer(j.info) || request == nil || !isAutoConnPubKey(request.SourceKey) || !isAutoConnPubKey(request.TargetKey) || request.SourceKey == request.TargetKey {
		return nil, errors.New("仅接受已认证发现层成员转发的发现请求")
	}
	// The other lighthouse supplies the observed QUIC endpoint of its authenticated client.
	ep, ok := discoveryEndpoint(request.SourceEndpoint)
	if !ok || !ep.Addr().IsGlobalUnicast() || ep.Addr().IsPrivate() {
		return nil, errors.New("跨灯塔源端点必须是公网地址")
	}
	return m.forwardDiscovery(ctx, request.SourceKey, request.TargetKey, ep.String())
}
