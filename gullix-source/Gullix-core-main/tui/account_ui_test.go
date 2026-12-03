package tui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"core/account"
	"core/auth"
	"core/desktopinit"
)

func makeAccountCheckServer(t *testing.T, fail bool) (*httptest.Server, string, *atomic.Int32) {
	t.Helper()
	dir := t.TempDir()
	if _, err := desktopinit.Create(dir, "Account-Test"); err != nil {
		t.Fatal(err)
	}
	id, err := readIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	credential := map[string]string{
		"token": strings.Repeat("a", 64), "publicKey": id.key, "username": "saved-user",
	}
	data, err := json.Marshal(credential)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config", "account.json"), data, 0600); err != nil {
		t.Fatal(err)
	}

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if fail {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"device binding revoked"}`))
			return
		}
		var request map[string]string
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/device/challenge":
			if request["token"] != credential["token"] || request["publicKey"] != id.key {
				t.Errorf("challenge did not use the saved device credential")
			}
			_, _ = w.Write([]byte(`{"challengeId":"tui-test","challenge":"gullix-tui-check"}`))
		case "/api/device/validate":
			if !auth.VerifySignature(id.key, []byte("gullix-tui-check"), request["signature"]) {
				t.Errorf("saved device identity did not sign the challenge")
			}
			response, _ := json.Marshal(map[string]string{"username": "saved-user", "publicKey": id.key})
			_, _ = w.Write(response)
		default:
			http.NotFound(w, r)
		}
	}))
	oldPortal := account.PortalURL
	account.PortalURL = server.URL
	t.Setenv("GULLIX_PORTAL_URL", "")
	t.Cleanup(func() {
		account.PortalURL = oldPortal
		server.Close()
	})
	return server, dir, &requests
}

func receiveAccountCheck(t *testing.T, m *terminal) {
	t.Helper()
	select {
	case change := <-m.updates:
		m.receive(change)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for automatic account verification")
	}
}

func TestStartupAutomaticallyChecksSavedAccount(t *testing.T) {
	_, dir, requests := makeAccountCheckServer(t, false)
	m := &terminal{
		host:    &localCore{dir: dir},
		ctx:     context.Background(),
		updates: make(chan update, 2),
		jobs:    make(map[string]bool),
	}
	m.id, _ = readIdentity(dir)

	m.startSavedAccountCheck()
	if !m.accountChecking {
		t.Fatal("saved credentials should start asynchronous verification")
	}
	receiveAccountCheck(t, m)
	m.workers.Wait()
	if m.accountChecking || m.accountProblem.zh != "" || m.account == nil || m.account.Username != "saved-user" {
		t.Fatalf("saved account was not verified: checking=%v account=%+v problem=%q", m.accountChecking, m.account, m.accountProblem.zh)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected one challenge/validate round trip, got %d requests", requests.Load())
	}
	if _, checked, err := m.host.checkAccount(context.Background(), false); err != nil || !checked {
		t.Fatalf("recently verified account should be reusable, checked=%v err=%v", checked, err)
	}
	if requests.Load() != 2 {
		t.Fatalf("recent verification was repeated instead of reused: %d requests", requests.Load())
	}
}

func TestStartupSkipsAccountCheckWithoutSavedCredentials(t *testing.T) {
	dir := t.TempDir()
	m := &terminal{host: &localCore{dir: dir}, ctx: context.Background(), updates: make(chan update, 1)}
	m.startSavedAccountCheck()
	if m.accountChecking || m.account != nil || m.accountProblem.zh != "" {
		t.Fatalf("a new device should remain unbound without making a request: %+v", m)
	}
	if _, err := os.Stat(filepath.Join(dir, "config", "account.json")); !os.IsNotExist(err) {
		t.Fatalf("startup created or unexpectedly found account credentials: %v", err)
	}
}

func TestStartupShowsSavedAccountValidationFailure(t *testing.T) {
	_, dir, _ := makeAccountCheckServer(t, true)
	m := &terminal{
		host:    &localCore{dir: dir},
		ctx:     context.Background(),
		updates: make(chan update, 2),
		jobs:    make(map[string]bool),
	}
	m.id, _ = readIdentity(dir)
	m.startSavedAccountCheck()
	receiveAccountCheck(t, m)
	m.workers.Wait()
	if m.accountChecking || m.account != nil || m.accountProblem.zh == "" {
		t.Fatalf("validation failure was not surfaced: checking=%v account=%+v problem=%q", m.accountChecking, m.account, m.accountProblem.zh)
	}
	m.prefs.Language = chinese
	if got := accountRowInfo(m.settingsRows()); got != "验证失败" {
		t.Fatalf("Chinese settings status = %q, want verification failure", got)
	}
	m.prefs.Language = english
	if got := accountRowInfo(m.settingsRows()); got != "Verification failed" {
		t.Fatalf("English settings status = %q, want verification failure", got)
	}
}

func accountRowInfo(rows []row) string {
	for _, item := range rows {
		if item.id == "account" {
			return item.info
		}
	}
	return ""
}
