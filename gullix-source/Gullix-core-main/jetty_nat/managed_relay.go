package JettyNat

import (
	"context"
	"core/logger"
	"core/relaypolicy"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type managedRelayController struct {
	registry *lighthouseRegistry
	mu       sync.Mutex
	rates    map[string]managedRate
	local    map[string]*localRelayRate
	exempt   map[string]bool
}

type managedRate struct {
	limiter  *relayBandwidthLimiter
	lastUsed time.Time
}

type localRelayRate struct {
	limiter *relayBandwidthLimiter
	users   int
}

func newManagedRelayController(registry *lighthouseRegistry) *managedRelayController {
	return &managedRelayController{registry: registry,
		rates: make(map[string]managedRate), local: make(map[string]*localRelayRate)}
}

func (c *managedRelayController) setLocalPolicy(policy relaypolicy.LighthousePolicy) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.exempt = make(map[string]bool, len(policy.Keys))
	if policy.Enabled {
		for _, key := range policy.Keys {
			c.exempt[key] = true
		}
	}
	for source, rate := range c.local {
		rate.limiter.setRate(c.localRate(source))
	}
}

func (c *managedRelayController) localRate(source string) int64 {
	if c.exempt[source] {
		return 0
	}
	return defaultRelayBytesPerSecond
}

func (c *managedRelayController) localLimiter(lifetime context.Context, source string) *relayBandwidthLimiter {
	source = strings.ToLower(source)
	c.mu.Lock()
	defer c.mu.Unlock()
	rate := c.local[source]
	if rate == nil {
		limiter := newRelayBandwidthLimiter(defaultRelayBytesPerSecond)
		limiter.setRate(c.localRate(source))
		rate = &localRelayRate{limiter: limiter}
		c.local[source] = rate
	}
	rate.users++
	context.AfterFunc(lifetime, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		rate.users--
		if rate.users == 0 {
			delete(c.local, source)
		}
	})
	return rate.limiter
}

func (c *managedRelayController) limiter(scope relaypolicy.Scope) *relayBandwidthLimiter {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for id, rate := range c.rates {
		if now.Sub(rate.lastUsed) > 2*time.Minute {
			delete(c.rates, id)
		}
	}
	rate := c.rates[scope.ID]
	if rate.limiter == nil {
		rate.limiter = newRelayBandwidthLimiter(defaultRelayBytesPerSecond)
	}
	rate.limiter.setRate(scope.BytesPerSecond)
	rate.lastUsed = now
	c.rates[scope.ID] = rate
	return rate.limiter
}

type managedRelayMeter struct {
	controller     *managedRelayController
	source, target string
	mu             sync.Mutex
	lease          *relayBlock
}

type relayBlock struct {
	id         string
	left, used int64
	expires    time.Time
	rate       *relayBandwidthLimiter
	inFlight   int
	idle       chan struct{}
	timer      *time.Timer
}

func (c *managedRelayController) open(ctx, lifetime context.Context, source, target string) (*managedRelayMeter, error) {
	m := &managedRelayMeter{controller: c, source: source, target: target}
	m.mu.Lock()
	err := m.renew(ctx)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	context.AfterFunc(lifetime, func() { m.flush(nil) })
	return m, nil
}

// renew, called while holding mu, buys one bounded
// allocation. A timeout can be retried without reserving another block.
func (m *managedRelayMeter) renew(ctx context.Context) error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	req := relaypolicy.LeaseRequest{ID: hex.EncodeToString(raw), SourceKey: m.source, TargetKey: m.target}
	var lease relaypolicy.Lease
	started := time.Now()
	err := m.call(ctx, "/api/relay/lease", req, &lease)
	if err != nil {
		var rejected lighthouseHTTPError
		if errors.As(err, &rejected) {
			switch rejected.status {
			case http.StatusPaymentRequired:
				return status.Error(codes.ResourceExhausted, "本月中继额度已用完，请在社区签到获取额度")
			case http.StatusForbidden, http.StatusUnauthorized:
				return status.Error(codes.FailedPrecondition, "中继需要有效的账户设备或免额度公钥")
			case http.StatusTooManyRequests:
				return status.Error(codes.ResourceExhausted, "设备中继会话过多，请稍后重试")
			}
		}
		return status.Error(codes.Unavailable, "中继流量授权暂不可用")
	}
	if lease.ID != req.ID || lease.Bytes <= 0 || lease.Bytes > relaypolicy.BlockSize || lease.ValidForMs <= 0 || lease.ValidForMs > 30_000 ||
		lease.Scope.ID == "" || len(lease.Scope.ID) > 80 || lease.Scope.BytesPerSecond < 0 || lease.Scope.BytesPerSecond > relaypolicy.MaxRate {
		return status.Error(codes.Unavailable, "中继流量授权响应无效")
	}
	block := &relayBlock{id: lease.ID, left: lease.Bytes, expires: started.Add(time.Duration(lease.ValidForMs) * time.Millisecond), rate: m.controller.limiter(lease.Scope)}
	m.lease = block
	block.timer = time.AfterFunc(time.Until(block.expires), func() { m.flush(block) })
	return nil
}

func (m *managedRelayMeter) call(ctx context.Context, path string, in, out any) error {
	err := m.controller.registry.request(ctx, http.MethodPost, path, in, out)
	var httpErr lighthouseHTTPError
	if err != nil && ctx.Err() == nil && (!errors.As(err, &httpErr) || httpErr.status >= 500) {
		err = m.controller.registry.request(ctx, http.MethodPost, path, in, out)
	}
	return err
}

func (m *managedRelayMeter) settle(ctx context.Context) error {
	block := m.lease
	if block == nil {
		return nil
	}
	report := relaypolicy.Report{ID: block.id, UsedBytes: block.used}
	var response struct {
		OK bool `json:"ok"`
	}
	if err := m.call(ctx, "/api/relay/report", report, &response); err != nil {
		return err
	}
	if !response.OK {
		return errors.New("中继用量未确认")
	}
	block.timer.Stop()
	m.lease = nil
	return nil
}

// A lease can only settle after every already-admitted write has completed.
// Both the timer and close callback are best-effort on shutdown. The server
// keeps unconfirmed bytes held so restarting a relay cannot restore spent quota.
func (m *managedRelayMeter) flush(expected *relayBlock) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		m.mu.Lock()
		block := m.lease
		if block == nil || expected != nil && block != expected {
			m.mu.Unlock()
			return
		}
		if block.inFlight == 0 {
			err := m.settle(ctx)
			m.mu.Unlock()
			if err != nil {
				logger.Sugar.Warn("中继用量暂未确认，额度保留待结算")
			}
			return
		}
		idle := block.idle
		m.mu.Unlock()
		select {
		case <-idle:
		case <-ctx.Done():
			return
		}
	}
}

func (m *managedRelayMeter) reserve(ctx context.Context, size int64) (*relayBlock, error) {
	for ctx.Err() == nil {
		m.mu.Lock()
		block := m.lease
		if block != nil && block.left >= size && time.Now().Before(block.expires) {
			if block.inFlight == 0 {
				block.idle = make(chan struct{})
			}
			block.inFlight++
			block.left -= size
			m.mu.Unlock()
			return block, nil
		}
		if block != nil && block.inFlight != 0 {
			idle := block.idle
			m.mu.Unlock()
			select {
			case <-idle:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		err := m.settle(ctx)
		if err == nil {
			err = m.renew(ctx)
		}
		if err == nil && m.lease.left < size {
			err = status.Error(codes.ResourceExhausted, "本月中继剩余额度不足以转发此数据包")
		}
		m.mu.Unlock()
		if err != nil {
			return nil, err
		}
	}
	return nil, ctx.Err()
}

// Only the relay's source leg invokes send. It accounts the UDP payload on
// both legs of the end-to-end stream once, before outer QUIC framing.
func (m *managedRelayMeter) send(ctx context.Context, size int, write func(time.Time) error) error {
	if size <= 0 {
		return errors.New("无效的中继数据包")
	}
	for {
		block, err := m.reserve(ctx, int64(size))
		if err != nil {
			return err
		}
		packet, cancel := context.WithDeadline(ctx, block.expires)
		err = block.rate.WaitN(packet, int64(size))
		if err == nil {
			err = packet.Err()
		}
		ready := err == nil
		if ready {
			err = write(block.expires)
		}
		cancel()
		m.mu.Lock()
		if err == nil {
			block.used += int64(size)
		} else {
			block.left += int64(size)
		}
		block.inFlight--
		if block.inFlight == 0 {
			close(block.idle)
		}
		m.mu.Unlock()
		if ready || !errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
			return err
		}
		// The rate slot fell beyond this block. Wait for expiry and acquire a new
		// allocation before retrying. Once a write starts, never retry its frame.
		expiry := time.NewTimer(time.Until(block.expires))
		select {
		case <-expiry.C:
		case <-ctx.Done():
			expiry.Stop()
			return ctx.Err()
		}
	}
}
