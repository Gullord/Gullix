package JettyNat

import (
	"strings"
	"testing"
)

func TestPeerPermissionsRequireWhitelistAndMatchForwardScope(t *testing.T) {
	key := strings.Repeat("ab", 32)
	cfg := &AppConfig{
		Whitelist: map[string]string{key: "peer"},
		PeerPermissions: map[string]PeerPermission{
			key: {
				TunJoin:       true,
				ForwardListen: []ForwardPermissionRule{{Network: "127.0.0.0/8", Protocol: "tcp", PortStart: 8000, PortEnd: 8100}},
				ForwardDial:   []ForwardPermissionRule{{Network: "10.20.0.0/16", Protocol: "any", PortStart: 443, PortEnd: 443}},
			},
		},
	}
	if !cfg.AllowsTunJoin(key) || !cfg.AllowsForward(key, CapabilityForwardListen, "127.0.0.1:8080", "tcp") {
		t.Fatal("expected granted permissions to allow the matching operations")
	}
	for _, endpoint := range []string{"127.0.0.1:8101", "127.0.0.1:8080"} {
		protocol := "tcp"
		if endpoint == "127.0.0.1:8080" {
			protocol = "udp"
		}
		if cfg.AllowsForward(key, CapabilityForwardListen, endpoint, protocol) {
			t.Fatalf("unexpected listener permission for %s/%s", endpoint, protocol)
		}
	}
	if !cfg.AllowsForward(key, CapabilityForwardDial, "10.20.1.3:443", "udp") {
		t.Fatal("any-protocol target rule was not honored")
	}
	if cfg.AllowsForward(key, CapabilityForwardDial, "169.254.169.254:443", "tcp") {
		t.Fatal("target outside the granted network was allowed")
	}
	delete(cfg.Whitelist, key)
	if cfg.AllowsTunJoin(key) || cfg.AllowsForward(key, CapabilityForwardListen, "127.0.0.1:8080", "tcp") {
		t.Fatal("a non-whitelisted peer retained feature permissions")
	}
}

func TestPeerPermissionMutationPersistsAndTrustRemovalClearsIt(t *testing.T) {
	t.Chdir(t.TempDir())
	key := strings.Repeat("cd", 32)
	cfg := &AppConfig{Whitelist: map[string]string{key: "peer"}}
	rule := ForwardPermissionRule{Network: "192.168.1.0/24", Protocol: "tcp", PortStart: 80, PortEnd: 80}
	if err := cfg.SetPeerPermission(key, CapabilityForwardDial, rule, false); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPeerPermissions(PeerPermissionsPath)
	if err != nil || len(loaded[key].ForwardDial) != 1 {
		t.Fatalf("permission was not persisted: %#v, %v", loaded, err)
	}
	if err := cfg.TrustPeer(key, "", true); err != nil {
		t.Fatal(err)
	}
	loaded, err = LoadPeerPermissions(PeerPermissionsPath)
	if err != nil || len(loaded) != 0 {
		t.Fatalf("trust removal left stale permissions: %#v, %v", loaded, err)
	}
}
