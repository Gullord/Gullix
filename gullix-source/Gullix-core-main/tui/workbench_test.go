package tui

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	pb "core/core_grpc"
	"core/desktopinit"
	"github.com/gdamore/tcell/v2"
	"google.golang.org/grpc"
)

func simulatedTerminal(t *testing.T, w, h int) (tcell.SimulationScreen, *terminal) {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(w, h)
	m := &terminal{host: &localCore{dir: t.TempDir()}, version: "0.7.3", pending: make(map[string]*pb.ConnEvent), jobs: make(map[string]bool)}
	m.prefs, _ = loadPreferences(m.host.dir)
	return s, m
}

func screenText(s tcell.SimulationScreen) string {
	var b strings.Builder
	cells, w, _ := s.GetContents()
	for i, c := range cells {
		if i%w == 0 {
			b.WriteByte('\n')
		}
		b.WriteString(string(c.Runes))
	}
	return b.String()
}

func press(m *terminal, key tcell.Key, r rune) { m.handleKey(tcell.NewEventKey(key, r, tcell.ModNone)) }

func TestWorkbenchNavigationAndSecretInput(t *testing.T) {
	for _, width := range []int{46, 116} {
		s, m := simulatedTerminal(t, width, 26)
		m.draw(s)
		if !strings.Contains(screenText(s), "GULLIX  /  TUI") {
			t.Fatal("identity header missing")
		}
		press(m, tcell.KeyRune, '2')
		press(m, tcell.KeyTab, 0)
		m.draw(s)
		if m.page != devicesPage || m.tabs[devicesPage] != 1 {
			t.Fatal("keyboard navigation did not switch to peer history")
		}
		press(m, tcell.KeyRune, 'f')
		for _, r := range "测试" {
			press(m, tcell.KeyRune, r)
		}
		press(m, tcell.KeyEnter, 0)
		if m.filters[devicesPage] != "测试" {
			t.Fatal("filter was not applied")
		}
		m.invoke("activate", nil, false)
		for _, r := range "GX1-hidden" {
			press(m, tcell.KeyRune, r)
		}
		m.draw(s)
		visible := screenText(s)
		if strings.Contains(visible, "GX1-hidden") || !strings.Contains(visible, "••••") {
			t.Fatal("activation form exposed the typed key")
		}
		press(m, tcell.KeyEsc, 0)
		if m.overlay != nil {
			t.Fatal("Escape did not close the overlay")
		}
	}
}

func TestApprovalUpdatesAreScopedToTheirStream(t *testing.T) {
	_, m := simulatedTerminal(t, 100, 26)
	c, old := &control{}, &control{}
	m.client = c
	a, b := &approvalPipe{}, &approvalPipe{}
	m.receive(update{c, approvalState{pipe: a}})
	request := &pb.ConnEvent{CorrId: "one", ExpiresAtUnixMs: time.Now().Add(time.Minute).UnixMilli(), Meta: map[string]string{"pub_key": strings.Repeat("a", 64), "name": "Test node"}}
	m.receive(update{c, approvalState{a, request}})
	if len(m.pending) != 1 {
		t.Fatal("valid request was not displayed")
	}
	rows := m.approvalRows()
	if len(rows) != 1 || len(rows[0].choices) != 5 {
		t.Fatal("expected all five choices")
	}
	m.receive(update{c, approvalState{pipe: b}})
	m.receive(update{c, approvalState{a, request}})
	m.receive(update{old, approvalState{b, request}})
	if len(m.pending) != 0 {
		t.Fatal("stale stream repopulated the approval queue")
	}
	m.receive(update{c, approvalState{b, request}})
	m.tick(time.Now().Add(2 * time.Minute))
	if len(m.pending) != 0 {
		t.Fatal("expired approval remained visible")
	}
}

func TestPreferencesAndQuotedCommands(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "config"), 0700); err != nil {
		t.Fatal(err)
	}
	p, err := loadPreferences(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err = applyPreference(p, "overview", []string{"core", "down"})
	if err != nil {
		t.Fatal(err)
	}
	p, _, err = applyPreference(p, "overview", []string{"activity", "toggle"})
	if err != nil {
		t.Fatal(err)
	}
	if err = p.save(dir); err != nil {
		t.Fatal(err)
	}
	p.Layout = "stack"
	if err = p.save(dir); err != nil {
		t.Fatal(err)
	}
	p, err = loadPreferences(dir)
	if err != nil || p.Cards[0] != "network" || !p.HiddenCards["activity"] || p.Layout != "stack" {
		t.Fatalf("reopen: %+v, %v", p, err)
	}
	args, err := splitCommand(`forward udp 127.0.0.1 "Office DNS" 53|54`)
	if err != nil || !slices.Equal(args, []string{"forward", "udp", "127.0.0.1", "Office DNS", "53|54"}) {
		t.Fatalf("parse: %q, %v", args, err)
	}
	if got := crop("网络拓扑", 5); got != "网络…" {
		t.Fatalf("unexpected grapheme clipping: %q", got)
	}
}

type legacyCore struct {
	pb.CoreEngineClient
	dialed bool
}

func (*legacyCore) GetViewInfo(context.Context, *pb.NullRequest, ...grpc.CallOption) (*pb.GetViewInfoResponse, error) {
	return &pb.GetViewInfoResponse{}, nil
}
func (c *legacyCore) Connect(context.Context, *pb.ConnectRequest, ...grpc.CallOption) (*pb.BaseResponse, error) {
	c.dialed = true
	return nil, errors.New("unexpected connection")
}

func TestPinnedAddressNeverFallsBackOnLegacyCore(t *testing.T) {
	old := &legacyCore{}
	_, err := execute(context.Background(), nil, &control{CoreEngineClient: old}, "connect", []string{"127.0.0.1:5502", strings.Repeat("a", 64)})
	if err == nil || old.dialed {
		t.Fatal("legacy core was allowed to attempt a pinned connection")
	}
}

func TestManagedCoreOwnershipAndCertificateRotation(t *testing.T) {
	binary := os.Getenv("GULLIX_TEST_BINARY")
	if binary == "" {
		t.Skip("set GULLIX_TEST_BINARY for process integration")
	}
	dir := t.TempDir()
	if _, err := desktopinit.Create(dir, "Terminal-Smoke"); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, port := listener.Addr().String(), udp.LocalAddr().(*net.UDPAddr).Port
	_ = listener.Close()
	_ = udp.Close()
	config := filepath.Join(dir, "config", "core.ini")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "127.0.0.1:9000", address, 1)
	text = strings.Replace(text, "listenPort = 5502", "listenPort = "+strconv.Itoa(port), 1)
	if err = os.WriteFile(config, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	host := &localCore{dir: dir, binary: binary}
	other := &localCore{dir: dir, binary: binary}
	start := func() {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := host.start(ctx); err != nil {
			t.Fatal(err)
		}
	}
	stop := func() {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := host.stop(ctx); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(stop)
	start()
	certPath := filepath.Join(dir, "config", "control-cert.pem")
	readCert := func() string {
		t.Helper()
		data, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := readCert()
	if err := other.start(context.Background()); err == nil || other.owned() {
		t.Fatal("a second terminal attempted to take ownership")
	}
	if err := other.stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if readCert() != before {
		t.Fatal("duplicate launch replaced the live control certificate")
	}
	stop()
	start()
	if readCert() == before {
		t.Fatal("restarted core reused the previous runtime certificate")
	}
	child := host.child.Load()
	_ = child.owner.Close()
	select {
	case <-child.done:
		if child.err != nil {
			t.Fatal(child.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("core did not exit after parent pipe closed")
	}
}
