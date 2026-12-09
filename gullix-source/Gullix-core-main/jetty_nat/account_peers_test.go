package JettyNat

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestAccountPeerMissRefreshesRosterWithCooldown(t *testing.T) {
	peer := strings.Repeat("a", 64)
	unknown := strings.Repeat("b", 64)
	var lookups int
	cfg := &AppConfig{accountPeerSync: accountPeerSync{
		ctx: t.Context(),
		lookup: func(context.Context) (map[string]string, error) {
			lookups++
			return map[string]string{peer: "Laptop"}, nil
		},
	}}
	cfg.refreshAccountPeerList(t.Context(), peer)
	if !cfg.IsKeyAllowed(peer) {
		t.Fatal("first handshake should see the newly added account peer")
	}
	cfg.refreshAccountPeerList(t.Context(), unknown)
	if lookups != 1 || cfg.IsKeyAllowed(unknown) {
		t.Fatalf("an unknown key should remain unauthorized without another request, got %d lookups", lookups)
	}
}

func TestAccountPeerTrustExpiresWithoutChangingManualTrust(t *testing.T) {
	accountPeer := strings.Repeat("a", 64)
	manualPeer := strings.Repeat("b", 64)
	unknownPeer := strings.Repeat("c", 64)
	cfg := &AppConfig{
		Whitelist:         map[string]string{manualPeer: "Manual"},
		accountPeers:      map[string]string{accountPeer: "Laptop"},
		accountPeersUntil: time.Now().Add(time.Minute),
	}
	if !cfg.IsKeyAllowed(accountPeer) || !cfg.IsKeyAllowed(manualPeer) || cfg.IsKeyAllowed(unknownPeer) {
		t.Fatal("only manual and current same-account keys should be allowed")
	}
	if _, stored := cfg.DTO().Whitelist[accountPeer]; stored {
		t.Fatal("account trust leaked into the editable manual whitelist")
	}
	cfg.accountPeers = nil
	if cfg.IsKeyAllowed(accountPeer) {
		t.Fatal("removed account peer remains trusted")
	}
	cfg.accountPeers = map[string]string{accountPeer: "Laptop"}
	cfg.accountPeersUntil = time.Now().Add(-time.Second)
	if cfg.IsKeyAllowed(accountPeer) || !cfg.IsKeyAllowed(manualPeer) {
		t.Fatal("only automatic trust should expire")
	}
}
