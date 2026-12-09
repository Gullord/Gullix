package JettyNat

import (
	"context"
	"core/relaypolicy"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLighthouseManagementPersistsAndReconcilesActiveSessions(t *testing.T) {
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, code := strings.Repeat("a", 64), strings.Repeat("b", 64)
	reports := make(chan relaypolicy.LighthouseManagementSync, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var report relaypolicy.LighthouseManagementSync
		if r.URL.Path != relaypolicy.LighthouseManagementPath || json.NewDecoder(r.Body).Decode(&report) != nil || !report.ValidSignature() {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		reports <- report
		desired := relaypolicy.LighthousePolicy{Revision: 2, Keys: []string{key}}
		if report.Applied.Revision == 0 {
			desired.Revision, desired.Enabled = 1, true
		}
		_ = json.NewEncoder(w).Encode(desired)
	}))
	defer server.Close()
	dir := t.TempDir()
	policyPath := filepath.Join(dir, "lighthouse-policy.json")
	management := lighthouseManagement{
		registry: &lighthouseRegistry{base: server.URL, key: hex.EncodeToString(pub), privateKey: private, client: server.Client()},
		applied:  appliedLighthousePolicy{LighthousePolicy: initialLighthousePolicy(key)}, policyFile: policyPath, bindFile: filepath.Join(dir, "lighthouse-bind-code"),
	}
	if err := os.WriteFile(management.bindFile, []byte(code+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	controller := newManagedRelayController(nil)
	controller.setLocalPolicy(management.applied.LighthousePolicy)
	active := controller.localLimiter(ctx, key)
	if err := management.sync(ctx, controller); err != nil {
		t.Fatal(err)
	}
	if report := <-reports; report.BindCode != code || !report.Applied.Enabled || len(report.Applied.Keys) != 1 {
		t.Fatalf("missing local policy in enrollment: %+v", report)
	}
	if _, err := os.Stat(management.bindFile); !os.IsNotExist(err) {
		t.Fatalf("binding code remained after success: %v", err)
	}
	management.policyFile = filepath.Join(dir, "missing", "policy.json")
	if err := management.sync(ctx, controller); err == nil {
		t.Fatal("applied policy despite failure to persist")
	}
	if report := <-reports; report.Applied.Revision != 1 || report.Rejected != 0 || active.bytesPerSecond != 0 {
		t.Fatalf("existing policy was not preserved: %+v", report)
	}
	management.policyFile = policyPath
	if err := management.sync(ctx, controller); err != nil {
		t.Fatal(err)
	}
	if report := <-reports; report.Applied.Revision != 1 || report.Rejected != 2 || active.bytesPerSecond != defaultRelayBytesPerSecond {
		t.Fatalf("recovery failed to update active limiter: %+v", report)
	}
	if err := management.sync(ctx, controller); err != nil {
		t.Fatal(err)
	}
	if report := <-reports; report.Applied.Revision != 2 || report.AppliedAt == 0 || report.Applied.Enabled || report.Rejected != 0 {
		t.Fatalf("recovered policy was not acknowledged: %+v", report)
	}
	var persisted relaypolicy.LighthousePolicy
	if data, err := os.ReadFile(policyPath); err != nil || json.Unmarshal(data, &persisted) != nil || persisted.Revision != 2 || persisted.Enabled {
		t.Fatalf("missing persisted policy: %+v, %v", persisted, err)
	}
}
