package JettyNat

import (
	"context"
	"core/jetty_grpc"
	"core/logger"
	"core/relaypolicy"
	"errors"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	_, known := a.federationMember(key)
	return known
}

func (a *AppConfig) federationMember(key string) (relaypolicy.Site, bool) {
	if !a.Lighthouse.Serve || !isAutoConnPubKey(key) || key == a.Key.PublicKey {
		return relaypolicy.Site{}, false
	}
	if a.Lighthouse.RegistryURL == "" {
		return relaypolicy.Site{PublicKey: key, Address: a.Lighthouse.FederationAddr}, key == a.Lighthouse.FederationKey
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	site, known := a.federationRoster[key]
	return site, known && time.Now().Before(a.federationUntil)
}

func (a *AppConfig) federationSites() []relaypolicy.Site {
	if a.Lighthouse.RegistryURL == "" {
		if a.federationPeer(a.Lighthouse.FederationKey) {
			return []relaypolicy.Site{{PublicKey: a.Lighthouse.FederationKey, Address: a.Lighthouse.FederationAddr}}
		}
		return nil
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if !time.Now().Before(a.federationUntil) {
		return nil
	}
	sites := make([]relaypolicy.Site, 0, len(a.federationRoster))
	for key, site := range a.federationRoster {
		if key != a.Key.PublicKey {
			sites = append(sites, site)
		}
	}
	sort.Slice(sites, func(i, j int) bool { return sites[i].PublicKey < sites[j].PublicKey })
	return sites
}

func (m *NatInfoManager) startFederation() {
	if m.registry == nil && !m.Config.federationPeer(m.Config.Lighthouse.FederationKey) {
		return
	}
	go func() {
		timer := time.NewTicker(12 * time.Second)
		defer timer.Stop()
		known := make(map[string]bool)
		lastEnrollment, nextPeer := "", ""
		for {
			if m.registry != nil {
				err := m.registry.refresh(m.Ctx, m.Config)
				if m.registry.community && m.Ctx.Err() == nil {
					message := "自建灯塔已接入公共灯塔池"
					if errors.Is(err, errLighthousePendingReview) {
						message = err.Error()
					} else if err != nil {
						message = "自建灯塔登记未成功，将自动重试: " + err.Error()
					}
					if message != lastEnrollment {
						logger.Sugar.Info(message)
						lastEnrollment = message
					}
				}
			}
			nextPeer = m.maintainFederatedPeers(known, nextPeer)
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
	if !m.currentOnlinePeer(candidate) || m.Config.federationPeer(target) || candidate.IsRelay() {
		return nil, status.Error(codes.NotFound, "目标未接入此灯塔")
	}
	if candidate.Addr == nil {
		return nil, status.Error(codes.Unavailable, "目标在灯塔在线，但没有可用地址")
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
		return nil, status.Errorf(codes.Unavailable, "灯塔无法通知在线目标：%s", status.Convert(err).Message())
	}
	return &jetty_grpc.JettyPubConnectRespown{Addr: targetAddr.String()}, nil
}

func (j *jettyControlServer) FederatedDiscover(ctx context.Context, request *jetty_grpc.FederatedDiscoveryRequest) (*jetty_grpc.JettyPubConnectRespown, error) {
	m := GetManager()
	if m == nil || j.info == nil || !m.currentOnlinePeer(j.info) || request == nil || !isAutoConnPubKey(request.SourceKey) || !isAutoConnPubKey(request.TargetKey) || request.SourceKey == request.TargetKey {
		return nil, errors.New("仅接受已认证发现层成员转发的发现请求")
	}
	member, ok := m.Config.federationMember(j.info.GetPubKey())
	if !ok {
		return nil, errors.New("仅接受已认证发现层成员转发的发现请求")
	}
	if member.Community && !j.info.allowDiscovery() {
		return nil, errors.New("发现请求过于频繁")
	}
	// The other lighthouse supplies the observed QUIC endpoint of its authenticated client.
	ep, ok := discoveryEndpoint(request.SourceEndpoint)
	if !ok || !relaypolicy.PublicEndpoint(ep.Addr()) {
		return nil, errors.New("跨灯塔源端点必须是公网地址")
	}
	return m.forwardDiscovery(ctx, request.SourceKey, request.TargetKey, ep.String())
}
