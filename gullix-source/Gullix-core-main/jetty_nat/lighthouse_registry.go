package JettyNat

import (
	"bytes"
	"context"
	"core/relaypolicy"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type lighthouseRegistry struct {
	base, key, token string
	client           *http.Client
	community        bool
	name, address    string
	privateKey       ed25519.PrivateKey
}

type lighthouseHTTPError struct{ status int }

func (e lighthouseHTTPError) Error() string {
	return fmt.Sprintf("灯塔控制服务 HTTP %d", e.status)
}

func validRegistryURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	ip, err := netip.ParseAddr(u.Hostname())
	return u.Scheme == "http" && err == nil && ip.IsLoopback()
}

func newLighthouseRegistry(config *AppConfig) (*lighthouseRegistry, error) {
	cfg := config.Lighthouse
	if cfg.RegistryURL == "" {
		return nil, nil
	}
	client := &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	registry := &lighthouseRegistry{base: strings.TrimRight(cfg.RegistryURL, "/"), key: strings.ToLower(config.Key.PublicKey), client: client}
	if cfg.CommunityAddress != "" {
		key, err := hex.DecodeString(config.Key.PrivateKey)
		if err != nil || len(key) != ed25519.PrivateKeySize {
			return nil, errors.New("自建灯塔身份无效")
		}
		registry.community, registry.name, registry.address, registry.privateKey = true, config.Common.Name, cfg.CommunityAddress, key
		return registry, nil
	}
	client.Timeout = 2500 * time.Millisecond
	file, err := os.Open(cfg.RegistryTokenFile)
	if err != nil {
		return nil, errors.New("无法读取灯塔集群凭据文件")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 128))
	token := strings.TrimSpace(string(data))
	if err != nil || len(data) == 128 || !isAutoConnPubKey(token) {
		return nil, errors.New("灯塔集群凭据格式无效")
	}
	registry.token = token
	return registry, nil
}

func (r *lighthouseRegistry) request(ctx context.Context, method, path string, input, result any) error {
	var body []byte
	if input != nil {
		var err error
		body, err = json.Marshal(input)
		if err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, r.base+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
		req.Header.Set("X-Gullix-Lighthouse", r.key)
		req.Header.Set(relaypolicy.CommunityCapabilityHeader, "1")
	}
	response, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return lighthouseHTTPError{response.StatusCode}
	}
	const maxSize = 16 * 1024
	reply, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil {
		return err
	}
	if len(reply) > maxSize || json.Unmarshal(reply, result) != nil {
		return errors.New("灯塔控制服务响应无效")
	}
	return nil
}

func (r *lighthouseRegistry) refresh(ctx context.Context, cfg *AppConfig) error {
	var reply struct {
		Sites []relaypolicy.Site `json:"sites"`
	}
	var err error
	if r.community {
		registration := relaypolicy.CommunityRegistration{PublicKey: r.key, Name: r.name, Address: r.address,
			Registry: r.base, IssuedAt: time.Now().Unix()}
		if err = registration.Sign(r.privateKey); err == nil {
			err = r.request(ctx, http.MethodPost, relaypolicy.CommunityRegistrationPath, registration, &reply)
		}
	} else {
		err = r.request(ctx, http.MethodGet, "/api/lighthouse/cluster", nil, &reply)
	}
	if err != nil {
		var status lighthouseHTTPError
		if errors.As(err, &status) && (status.status == http.StatusUnauthorized || status.status == http.StatusForbidden ||
			r.community && status.status == http.StatusConflict) {
			cfg.setFederationRoster(nil)
		}
		return err
	}
	if len(reply.Sites) > relaypolicy.MaxSites {
		return errors.New("灯塔集群规模超出上限")
	}
	roster := make(map[string]relaypolicy.Site, len(reply.Sites))
	for _, site := range reply.Sites {
		if !isAutoConnPubKey(site.PublicKey) || validateAutoConnAddr(site.Address) != nil || roster[site.PublicKey].PublicKey != "" {
			return errors.New("灯塔集群成员格式无效")
		}
		roster[site.PublicKey] = site
	}
	if _, ok := roster[r.key]; !ok {
		cfg.setFederationRoster(nil)
		return errors.New("本灯塔未获准加入集群")
	}
	cfg.setFederationRoster(roster)
	return nil
}

func (a *AppConfig) setFederationRoster(roster map[string]relaypolicy.Site) {
	a.mu.Lock()
	a.federationRoster = roster
	a.federationUntil = time.Now().Add(90 * time.Second)
	a.mu.Unlock()
}

func (a *AppConfig) managedRelayEnabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Lighthouse.Serve && a.Lighthouse.ManagedRelay && time.Now().Before(a.federationUntil) && a.federationRoster[a.Key.PublicKey].ManagedRelay
}

func (m *NatInfoManager) dialFederatedSite(ctx context.Context, key, address string) error {
	host, rawPort, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	var last error
	for _, ip := range ips {
		if !relaypolicy.PublicEndpoint(ip) {
			continue
		}
		_, last = m.dialPeerWithApproval(ctx, net.UDPAddrFromAddrPort(netip.AddrPortFrom(ip.Unmap(), uint16(port))), nil, key, 4*time.Second, false)
		if last == nil {
			return nil
		}
	}
	if last != nil {
		return last
	}
	return errors.New("灯塔没有可用的公网端点")
}

func (m *NatInfoManager) maintainFederatedPeers(known map[string]bool) {
	var workers sync.WaitGroup
	for _, site := range m.Config.federationSites() {
		known[site.PublicKey] = true
		peer, _ := m.GetInfoByPubKey(site.PublicKey)
		if m.currentOnlinePeer(peer) || site.Address == "" {
			continue
		}
		workers.Go(func() {
			ctx, cancel := context.WithTimeout(m.Ctx, 6*time.Second)
			defer cancel()
			_ = m.dialFederatedSite(ctx, site.PublicKey, site.Address)
		})
	}
	for key := range known {
		if !m.Config.federationPeer(key) {
			if peer, ok := m.GetInfoByPubKey(key); ok {
				_ = peer.Close()
			}
			delete(known, key)
		}
	}
	workers.Wait()
}
