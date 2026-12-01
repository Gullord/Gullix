package tui

import (
	"context"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"core/account"
	pb "core/core_grpc"
)

const discoveryInterval = 15 * time.Second

type beacon struct {
	account.Lighthouse
	latency time.Duration
	problem message
}

type discoveryRound struct {
	pool    []account.Lighthouse
	fetched time.Time
	results []beacon
}

func validEndpoint(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	n, convErr := strconv.Atoi(port)
	return err == nil && convErr == nil && n > 0 && n <= 65535 && host != "" && !strings.ContainsAny(host, " \t\n\r/\\@?#")
}

func loadDiscoveryPool(ctx context.Context, previous []account.Lighthouse) []account.Lighthouse {
	if len(previous) == 0 && os.Getenv("GULLIX_PORTAL_URL") == "" && account.PortalURL == "https://2t2t.top" {
		previous = []account.Lighthouse{{Name: "Gullix 灯塔 01", Address: "2t2t.top:5504",
			PublicKey: "460d67711a316388394855f0eb6d8c8e9903eefa20909935361b5afebdb077d3"}}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	portal, err := account.DefaultClient()
	if err != nil {
		return previous
	}
	pool, err := portal.Lighthouses(ctx)
	if err != nil {
		return previous
	}
	seen := make(map[string]bool)
	for i, entry := range pool {
		key := strings.ToLower(strings.TrimSpace(entry.PublicKey))
		if seen[key] || !validKey(key) || !validEndpoint(entry.Address) || entry.Name == "" || len(entry.Name) > 192 ||
			strings.ContainsAny(entry.Name, "\r\n\x00=") {
			return previous
		}
		seen[key] = true
		pool[i].PublicKey = key
	}
	return pool
}

func checkDiscovery(ctx context.Context, c *control, cfg *pb.AppConfigDTO, previous discoveryRound) discoveryRound {
	next := discoveryRound{pool: previous.pool, fetched: previous.fetched}
	if time.Since(next.fetched) >= 10*time.Minute {
		next.pool = loadDiscoveryPool(ctx, next.pool)
		// Remove only entries previously installed by the directory. Manual
		// discovery peers remain available.
		for _, prior := range previous.pool {
			if label := cfg.GetWhitelist()[prior.PublicKey]; discoveryRole(label) && !slices.ContainsFunc(next.pool, func(l account.Lighthouse) bool { return l.PublicKey == prior.PublicKey }) {
				call, cancel := context.WithTimeout(ctx, rpcTimeout)
				_, _ = c.TrustPeer(call, &pb.TrustPeerRequest{PublicKey: prior.PublicKey, Remove: true})
				_, _ = c.DisconnectInfoByName(call, &pb.GetInfoByNameRequest{Name: prior.PublicKey})
				cancel()
			}
		}
		next.fetched = time.Now()
	}
	next.results = make([]beacon, len(next.pool))
	var workers sync.WaitGroup
	for i, entry := range next.pool {
		workers.Go(func() {
			next.results[i] = beacon{Lighthouse: entry}
			call, cancel := context.WithTimeout(ctx, 22*time.Second)
			defer cancel()
			err := connectLighthouse(call, c, cfg, entry)
			if err == nil {
				check, stop := context.WithTimeout(call, rpcTimeout)
				start := time.Now()
				peers, queryErr := c.GetInfoConnections(check, &pb.GetInfoByNameRequest{Name: entry.PublicKey})
				stop()
				if queryErr != nil {
					err = queryErr
				} else if !peers.GetSuccess() {
					err = tr("灯塔注册探测未通过", "Lighthouse registration check failed")
				} else {
					for _, key := range peers.GetList() {
						if key == cfg.GetPublicKey() {
							next.results[i].latency = max(time.Millisecond, time.Since(start))
							return
						}
					}
					err = tr("灯塔尚未确认本机注册", "The lighthouse has yet to confirm this device’s registration")
				}
			}
			next.results[i].problem = rpcMessage(err)
		})
	}
	workers.Wait()
	return next
}

func connectLighthouse(ctx context.Context, c *control, cfg *pb.AppConfigDTO, site account.Lighthouse) error {
	if cfg == nil {
		return tr("无法读取设备身份", "Could not read the device identity")
	}
	if !validEndpoint(site.Address) || !validKey(site.PublicKey) || site.PublicKey == cfg.GetPublicKey() {
		return tr("灯塔需要有效的 host:port 和其他设备的 64 位公钥", "Enter a valid lighthouse host:port and the other device’s 64-character key")
	}
	label, exists := cfg.GetWhitelist()[site.PublicKey]
	if exists && !discoveryRole(label) {
		return tr("%s 已作为普通设备信任", "%s is already trusted as a regular device", site.Name)
	}
	if desired := site.TrustLabel(); label != desired {
		if _, err := checked(c.TrustPeer(ctx, &pb.TrustPeerRequest{PublicKey: site.PublicKey, Label: desired})); err != nil {
			return err
		}
	}
	_, err := checked(c.Connect(ctx, &pb.ConnectRequest{Target: site.Address, DiscoveryPublicKey: site.PublicKey}))
	return err
}

func observe(history []time.Duration, sample time.Duration) []time.Duration {
	if len(history) == 8 {
		history = history[1:]
	}
	return append(history, sample)
}

// A failed probe costs one second. A stable candidate with lower latency ranks first.
func beaconScore(history []time.Duration) (float64, float64) {
	if len(history) == 0 {
		return 0, 0
	}
	var ok int
	var sum time.Duration
	for _, sample := range history {
		if sample > 0 {
			ok++
			sum += sample
		} else {
			sum += time.Second
		}
	}
	return float64(sum.Milliseconds()) / float64(len(history)), 100 * float64(ok) / float64(len(history))
}
