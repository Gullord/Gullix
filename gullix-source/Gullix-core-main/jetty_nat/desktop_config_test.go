package JettyNat

import (
	"os"
	"strings"
	"testing"
)

func TestTrustPeerPersistsAndRejectsInjection(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := &AppConfig{Whitelist: map[string]string{}}
	key := strings.Repeat("ab", 32)
	if err := cfg.TrustPeer(key, "NAS", false); err != nil {
		t.Fatal(err)
	}
	if !cfg.IsKeyAllowed(key) {
		t.Fatal("not authorized")
	}
	saved, err := LoadWhitelist(WhiteListPath)
	if err != nil || saved[key] != "NAS" {
		t.Fatal("not persisted")
	}
	if cfg.TrustPeer(key, "bad\nvalue", false) == nil {
		t.Fatal("injection accepted")
	}
	if err := cfg.TrustPeer(key, "", true); err != nil {
		t.Fatal(err)
	}
	if cfg.IsKeyAllowed(key) {
		t.Fatal("still authorized")
	}
}
func TestSaveDesktopNamePreservesIdentityAndUnknownFields(t *testing.T) {
	t.Chdir(t.TempDir())
	os.MkdirAll("config", 0700)
	data := startupConfigText(t) + "\n[Extra]\nKeep = value\n"
	os.WriteFile(ConfigPath, []byte(data), 0600)
	if err := SaveDesktopName("新名称"); err != nil {
		t.Fatal(err)
	}
	next, err := LoadConfig(ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if next.Common.Name != "新名称" {
		t.Fatal("name not saved")
	}
	bytes, _ := os.ReadFile(ConfigPath)
	if !strings.Contains(string(bytes), "Keep") || !strings.Contains(string(bytes), "value") {
		t.Fatal("unknown field lost")
	}
	if err := SaveDesktopName("bad|name"); err == nil {
		t.Fatal("accepted bad name")
	}
}

// Public keys must select the intended peer even when display names collide.
func TestDesktopPeerLookupByPublicKey(t *testing.T) {
	first := &Info{Name: "same-name", PublicKey: strings.Repeat("a", 64)}
	second := &Info{Name: "same-name", PublicKey: strings.Repeat("b", 64)}
	manager := &NatInfoManager{jetty: map[string]*Info{first.PublicKey: first, second.PublicKey: second}}
	for _, expected := range []*Info{first, second} {
		actual, ok := manager.GetByName(expected.PublicKey)
		if !ok || actual != expected {
			t.Fatal("public-key lookup selected the wrong peer")
		}
	}
	if _, ok := manager.GetByName("unknown"); ok {
		t.Fatal("unknown peer resolved")
	}
}
