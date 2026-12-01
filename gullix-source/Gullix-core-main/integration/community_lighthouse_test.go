package integration

import (
	"context"
	pb "core/core_grpc"
	"core/relaypolicy"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"gopkg.in/ini.v1"
)

func TestCommunityLighthouseProvesItsLiveUDPIdentity(t *testing.T) {
	binary := os.Getenv("GULLIX_TEST_BINARY")
	if binary == "" {
		t.Skip("set GULLIX_TEST_BINARY for process integration")
	}
	registered := make(chan relaypolicy.Site, 1)
	directory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request relaypolicy.CommunityRegistration
		if r.URL.Path != relaypolicy.CommunityRegistrationPath || r.Method != http.MethodPost ||
			json.NewDecoder(r.Body).Decode(&request) != nil || !request.ValidSignature() {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := relaypolicy.ProbeLighthouse(ctx, request.Address, request.PublicKey); err != nil {
			t.Logf("UDP verification: %v", err)
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		site := relaypolicy.Site{PublicKey: request.PublicKey, Name: request.Name, Address: request.Address, Community: true, ManagedRelay: true}
		_ = json.NewEncoder(w).Encode(map[string]any{"sites": []relaypolicy.Site{site}})
		select {
		case registered <- site:
		default:
		}
	}))
	defer directory.Close()
	lighthouse := startNode(t, binary, "community-lighthouse", func(cfg *ini.File) {
		common, light := cfg.Section("CommonConfig"), cfg.Section("LighthouseConfig")
		common.Key("WhiteListMode").SetValue("false")
		light.Key("Serve").SetValue("true")
		light.Key("CommunityRelay").SetValue("true")
		light.Key("RegistryURL").SetValue(directory.URL)
		light.Key("CommunityAddress").SetValue("127.0.0.1:" + common.Key("listenPort").String())
	})
	select {
	case site := <-registered:
		if site.PublicKey != lighthouse.pub || site.Address != lighthouse.udp {
			t.Fatalf("unexpected directory entry: %+v", site)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("community lighthouse did not enroll")
	}
	ctx, cancel := context.WithTimeout(lighthouse.ctx, 5*time.Second)
	defer cancel()
	if err := relaypolicy.ProbeLighthouse(ctx, lighthouse.udp, strings.Repeat("f", 64)); err == nil {
		t.Fatal("probe accepted a mismatched public key")
	}
	peers, err := lighthouse.api.GetAllConnections(ctx, &pb.GetAllConnectionsRequest{})
	if err != nil || len(peers.GetList()) != 0 {
		t.Fatalf("registry probe appeared as a device connection: %v", err)
	}

	source := startNode(t, binary, "community-source")
	target := startNode(t, binary, "community-target")
	for _, pair := range [][2]*node{{source, target}, {target, source}} {
		local, remote := pair[0], pair[1]
		response, err := local.api.TrustPeer(local.ctx, &pb.TrustPeerRequest{PublicKey: remote.pub, Label: remote.pub})
		must(t, response, err)
		label := relaypolicy.ManagedRelayLabel + "community test"
		if local == source {
			// A regular role forces fallback to relay without querying discovery first.
			label = "relay fixture"
		}
		response, err = local.api.TrustPeer(local.ctx, &pb.TrustPeerRequest{PublicKey: lighthouse.pub, Label: label})
		must(t, response, err)
		connect := &pb.ConnectRequest{Target: lighthouse.udp}
		if local == target {
			connect.DiscoveryPublicKey = lighthouse.pub
		}
		call, stop := context.WithTimeout(local.ctx, 8*time.Second)
		response, err = local.api.Connect(call, connect)
		stop()
		must(t, response, err)
	}
	call, done := context.WithTimeout(source.ctx, 25*time.Second)
	defer done()
	response, err := source.api.Connect(call, &pb.ConnectRequest{Target: target.pub})
	must(t, response, err)
	topology, err := source.api.GetLocalTopology(call, &pb.NullRequest{})
	if err != nil || topology.GetNodes()[source.pub].GetRelay()[target.pub] != lighthouse.pub {
		t.Fatalf("expected a community relay path: %v", err)
	}
}
