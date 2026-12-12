package JettyNat

import (
	"core/relaypolicy"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCommunityRegistryWaitsForApproval(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(public)
	peerKey := strings.Repeat("a", 64)
	sites := []relaypolicy.Site{{PublicKey: key, Address: "192.0.2.1:5504"}, {PublicKey: peerKey, Address: "192.0.2.2:5504"}}
	var approved atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !approved.Load() {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		_ = json.NewEncoder(w).Encode(relaypolicy.DirectoryPage{Sites: sites})
	}))
	defer server.Close()
	registry := lighthouseRegistry{base: server.URL, client: server.Client(), community: true,
		key: key, privateKey: private, name: "Volunteer", address: sites[0].Address}
	cfg := &AppConfig{}
	cfg.Lighthouse.Serve = true
	cfg.Lighthouse.RegistryURL = server.URL
	cfg.Key.PublicKey = key
	cfg.setFederationRoster(map[string]relaypolicy.Site{peerKey: sites[1]})
	if err := registry.refresh(t.Context(), cfg); !errors.Is(err, errLighthousePendingReview) {
		t.Fatalf("expected pending review, got %v", err)
	}
	if len(cfg.federationSites()) != 0 {
		t.Fatal("pending lighthouse retained federation peers")
	}
	approved.Store(true)
	if err := registry.refresh(t.Context(), cfg); err != nil || !cfg.federationPeer(peerKey) {
		t.Fatalf("approved lighthouse did not load federation peers: %v", err)
	}
}
