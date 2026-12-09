package JettyNat

import (
	"context"
	"core/relaypolicy"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommunityRelaySharesGuestRateAndExemptsOnlyItsOwner(t *testing.T) {
	controller := newManagedRelayController(nil)
	lifetime, stop := context.WithCancel(context.Background())
	defer stop()
	controller.setLocalPolicy(initialLighthousePolicy("OWNER-KEY"))
	owner := controller.localLimiter(lifetime, "owner-key")
	guest := controller.localLimiter(lifetime, "guest-key")
	parallel := controller.localLimiter(lifetime, "guest-key")
	if guest != parallel || guest.bytesPerSecond != 10*1024*1024 || owner.bytesPerSecond != 0 {
		t.Fatalf("unexpected community relay bandwidth: guest %d, owner %d", guest.bytesPerSecond, owner.bytesPerSecond)
	}
	if err := guest.WaitN(lifetime, 10*1024*1024); err != nil {
		t.Fatal(err)
	}
	deadline, cancel := context.WithTimeout(lifetime, 100*time.Millisecond)
	defer cancel()
	if err := parallel.WaitN(deadline, 1024); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("parallel guest session bypassed the combined limit: %v", err)
	}
	for range 2 {
		if err := owner.WaitN(deadline, 10*1024*1024); err != nil {
			t.Fatalf("owner traffic was throttled: %v", err)
		}
	}
	controller.setLocalPolicy(relaypolicy.LighthousePolicy{Enabled: true, Keys: []string{"guest-key"}})
	if owner.bytesPerSecond != defaultRelayBytesPerSecond || guest.bytesPerSecond != 0 || parallel.bytesPerSecond != 0 {
		t.Fatal("active relay sessions did not switch to the new policy")
	}
	controller.setLocalPolicy(relaypolicy.LighthousePolicy{Keys: []string{"guest-key"}})
	if guest.bytesPerSecond != defaultRelayBytesPerSecond {
		t.Fatal("disabling exemptions did not restore the normal limit")
	}
}

func TestPeerBlocksPersistAndExpire(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "core.ini")
	blocked, paused := strings.Repeat("a", 64), strings.Repeat("b", 64)
	cfg := &AppConfig{Whitelist: map[string]string{blocked: "trusted"}}
	if err := cfg.loadPeerBlocks(configPath); err != nil {
		t.Fatal(err)
	}
	if err := cfg.savePeerBlock(blocked, "example", false, false); err != nil {
		t.Fatal(err)
	}
	if err := cfg.savePeerBlock(paused, "example", false, true); err != nil {
		t.Fatal(err)
	}
	if !cfg.PeerBlocked(blocked) || !cfg.PeerBlocked(paused) || !cfg.IsKeyAllowed(blocked) {
		t.Fatal("permanent and temporary policy should apply independently of prior trust")
	}
	reloaded := &AppConfig{}
	if err := reloaded.loadPeerBlocks(configPath); err != nil {
		t.Fatal(err)
	}
	if entries := reloaded.PeerBlacklist(); len(entries) != 1 || entries[blocked] != "example" {
		t.Fatalf("incorrect blacklist: %v", entries)
	}
	if !reloaded.PeerBlocked(paused) || reloaded.peerBlocks[paused].Until.Sub(time.Now()) < 4*time.Minute {
		t.Fatal("temporary denial should persist across process restart")
	}
	reloaded.peerBlocks[paused] = peerBlock{Label: "expired", Until: time.Now().Add(-time.Second)}
	if reloaded.PeerBlocked(paused) {
		t.Fatal("expired denial still blocks connections")
	}
	if err := reloaded.savePeerBlock(blocked, "", true, false); err != nil || reloaded.PeerBlocked(blocked) {
		t.Fatalf("could not unblock peer: %v", err)
	}
}

func TestRelayBandwidthIsSharedAndCancelable(t *testing.T) {
	peer := &Info{}
	first, second := &relayForward{}, &relayForward{}
	first.setRelayBandwidth(peer.relayBandwidthForPeer())
	second.setRelayBandwidth(peer.relayBandwidthForPeer())
	if first.bandwidth != second.bandwidth || first.bandwidth.bytesPerSecond != 10*1024*1024 {
		t.Fatal("relays from one source must share a 10 MiB/s budget")
	}
	if err := first.waitRelayBandwidth(context.Background(), 10*1024*1024); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := second.waitRelayBandwidth(ctx, 4096); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("parallel forwarding bypassed the budget: %v", err)
	}
	if err := (&relayForward{}).waitRelayBandwidth(ctx, 4096); err != nil {
		t.Fatalf("unrelated forwarding was rate limited: %v", err)
	}
}
