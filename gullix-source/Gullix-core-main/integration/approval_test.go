package integration

import (
	"context"
	pb "core/core_grpc"
	"os"
	"strings"
	"testing"
	"time"

	"gopkg.in/ini.v1"
)

func TestUnknownPeerApprovalViaDiscoveryAndRelay(t *testing.T) {
	binary := os.Getenv("GULLIX_TEST_BINARY")
	if binary == "" {
		t.Skip("set GULLIX_TEST_BINARY for process integration")
	}
	for _, mode := range []string{"discovery", "relay"} {
		t.Run(mode, func(t *testing.T) {
			a := startNode(t, binary, "requester#panda")
			b := startNode(t, binary, "receiver#koala")
			via := startNode(t, binary, mode, func(cfg *ini.File) {
				if mode == "discovery" {
					cfg.Section("LighthouseConfig").Key("Serve").SetValue("true")
					cfg.Section("CommonConfig").Key("WhiteListMode").SetValue("false")
				}
			})
			for _, n := range []*node{a, b} {
				label := "test peer"
				if mode == "discovery" {
					label = "@lighthouse: test discovery"
				} else {
					r, err := via.api.TrustPeer(via.ctx, &pb.TrustPeerRequest{PublicKey: n.pub})
					must(t, r, err)
				}
				r, err := n.api.TrustPeer(n.ctx, &pb.TrustPeerRequest{PublicKey: via.pub, Label: label})
				must(t, r, err)
				request := &pb.ConnectRequest{Target: via.udp}
				if mode == "discovery" {
					request.DiscoveryPublicKey = via.pub
				}
				r, err = n.api.Connect(n.ctx, request)
				must(t, r, err)
			}
			// The requester trusts the receiver locally. The receiver still needs to
			// decide whether to admit the requester, and grants only this session.
			r, err := a.api.TrustPeer(a.ctx, &pb.TrustPeerRequest{PublicKey: b.pub, Label: "receiver"})
			must(t, r, err)
			ctx, cancel := context.WithTimeout(b.ctx, 18*time.Second)
			defer cancel()
			approvals, err := b.api.BindConnectEvent(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := approvals.Send(&pb.Decision{}); err != nil {
				t.Fatal(err)
			}
			// Receiving the initial stream headers ensures the receiver is subscribed.
			if _, err := approvals.Header(); err != nil {
				t.Fatal(err)
			}
			dial, stopDial := context.WithTimeout(a.ctx, 15*time.Second)
			defer stopDial()
			result := make(chan error, 1)
			go func() {
				_, err := a.api.Connect(dial, &pb.ConnectRequest{Target: b.pub})
				result <- err
			}()
			type approvalResult struct {
				event *pb.ConnEvent
				err   error
			}
			pending := make(chan approvalResult, 1)
			go func() {
				event, err := approvals.Recv()
				pending <- approvalResult{event, err}
			}()
			var event *pb.ConnEvent
			select {
			case err := <-result:
				t.Fatalf("connection completed before the approval event: %v", err)
			case received := <-pending:
				event = received.event
				if received.err != nil || event.GetConnId() != a.pub || event.GetClosed() {
					t.Fatalf("expected the verified source to request approval: %v, %v", event, received.err)
				}
			}
			select {
			case err := <-result:
				t.Fatalf("connection completed before the decision: %v", err)
			default:
			}
			if err := approvals.Send(&pb.Decision{CorrId: event.CorrId, Allow: true}); err != nil {
				t.Fatal(err)
			}
			if err := <-result; err != nil {
				t.Fatal(err)
			}
			settings, err := b.api.GetCoreConfig(ctx, &pb.GetCoreConfigRequest{})
			if err != nil {
				t.Fatal(err)
			}
			if _, has := settings.GetData().GetWhitelist()[a.pub]; has {
				t.Fatal("once-only approval added permanent trust")
			}
			if mode == "relay" {
				graph, err := a.api.GetLocalTopology(dial, &pb.NullRequest{})
				if err != nil || graph.GetNodes()[a.pub].GetRelay()[b.pub] != via.pub {
					t.Fatalf("approved peer should be connected through the relay: %v", err)
				}
			}
			stats, err := a.api.GetPeerTraffic(dial, &pb.PeerTrafficRequest{PublicKey: b.pub})
			if err != nil || stats.GetBytesSent() == 0 || stats.GetBytesReceived() == 0 {
				t.Fatalf("missing session counters: %v, %v", stats, err)
			}
			r, err = b.api.SetPeerBlock(ctx, &pb.SetPeerBlockRequest{PublicKey: a.pub, Label: "test block"})
			must(t, r, err)
			blocked, err := b.api.GetPeerBlacklist(ctx, &pb.NullRequest{})
			if err != nil || blocked.GetPeers()[a.pub] != "test block" {
				t.Fatalf("missing blocked peer: %v, %v", blocked, err)
			}
			if _, err := b.api.Connect(ctx, &pb.ConnectRequest{Target: a.pub}); err == nil || !strings.Contains(err.Error(), "目标设备已被屏蔽") {
				t.Fatalf("outgoing connection bypassed blacklist: %v", err)
			}
		})
	}
}
