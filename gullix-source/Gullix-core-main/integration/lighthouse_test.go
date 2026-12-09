package integration

import (
	"context"
	pb "core/core_grpc"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gopkg.in/ini.v1"
)

func TestLighthouseIdentityDiscoveryAndFailure(t *testing.T) {
	binary := os.Getenv("GULLIX_TEST_BINARY")
	if binary == "" {
		t.Skip("set GULLIX_TEST_BINARY for process integration")
	}
	address, key := os.Getenv("GULLIX_LIGHTHOUSE_ADDRESS"), os.Getenv("GULLIX_LIGHTHOUSE_KEY")
	var lighthouse *node
	if address == "" {
		lighthouse = startNode(t, binary, "integration-lighthouse", func(c *ini.File) {
			c.Section("LighthouseConfig").Key("Serve").SetValue("true")
			c.Section("CommonConfig").Key("WhiteListMode").SetValue("false")
			c.Section("ForwardConfig").Key("On").SetValue("false")
		})
		address, key = lighthouse.udp, lighthouse.pub
	}
	if len(key) != 64 {
		t.Fatal("missing lighthouse public key")
	}
	a := startNode(t, binary, "lighthouse-test-A")
	b := startNode(t, binary, "lighthouse-test-B")
	missingKey := strings.Repeat("af", 32)
	checkFailure := func(target string, wantCode codes.Code, wantDetail string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		_, err := a.api.Connect(ctx, &pb.ConnectRequest{Target: target})
		if status.Code(err) != wantCode || !strings.Contains(status.Convert(err).Message(), wantDetail) {
			t.Fatalf("connect %s: got %v, want %v with %q", target, err, wantCode, wantDetail)
		}
	}
	checkFailure(missingKey, codes.Unavailable, "本机没有可用的灯塔")
	endpoint, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer endpoint.Close()
	checkFailure(endpoint.LocalAddr().String(), codes.Unavailable, "无法连接目标地址")
	for _, n := range []*node{a, b} {
		r, e := n.api.TrustPeer(n.ctx, &pb.TrustPeerRequest{PublicKey: key, Label: "@lighthouse: integration"})
		must(t, r, e)
		ctx, cancel := context.WithTimeout(n.ctx, 25*time.Second)
		r, e = n.api.DirectConnect(ctx, &pb.DirectConnectRequest{Addr: address})
		cancel()
		must(t, r, e)
		var last error
		ready := false
		for i := 0; i < 40; i++ {
			response, e := n.api.GetInfoConnections(n.ctx, &pb.GetInfoByNameRequest{Name: key})
			last = e
			if e == nil && response.Success && len(response.List) == 1 && response.List[0] == n.pub {
				ready = true
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if !ready {
			t.Fatalf("lighthouse did not confirm own identity: %v", last)
		}
	}
	// Allow the server heartbeat to mark the target online before discovery.
	time.Sleep(2300 * time.Millisecond)
	if lighthouse != nil {
		checkFailure(missingKey, codes.NotFound, "已查询的灯塔中没有该设备")
	}
	r, e := a.api.TrustPeer(a.ctx, &pb.TrustPeerRequest{PublicKey: b.pub, Label: "B"})
	must(t, r, e)
	r, e = b.api.TrustPeer(b.ctx, &pb.TrustPeerRequest{PublicKey: a.pub, Label: "A"})
	must(t, r, e)
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	r, e = a.api.ToPubKeyConnect(ctx, &pb.ToPubKeyConnectRequest{PubKey: b.pub})
	must(t, r, e)
	peers, e := a.api.GetAllConnections(a.ctx, &pb.GetAllConnectionsRequest{})
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, p := range peers.List {
		if p.PublicKey == b.pub {
			found = true
		}
	}
	if !found {
		t.Fatal("discovered peer identity missing")
	}
	t.Log("two independent identities registered; lighthouse health and public-key discovery passed")
	if lighthouse != nil {
		r, e = a.api.SetNewForward(a.ctx, &pb.SetNewForwardRequest{IP: "127.0.0.1", Proto: "tcp", Ports: []string{"43210"}, Notice: "must remain private from lighthouse"})
		must(t, r, e)
		forwards, e := lighthouse.api.GetInfoForwards(lighthouse.ctx, &pb.GetInfoByNameRequest{Name: a.pub})
		if e != nil {
			t.Fatal(e)
		}
		if len(forwards.List) != 0 {
			t.Fatal("lighthouse could enumerate device services")
		}
		r, e = lighthouse.api.CloseCore(lighthouse.ctx, &pb.GetAllConnectionsRequest{})
		must(t, r, e)
		select {
		case <-lighthouse.done:
		case <-time.After(5 * time.Second):
			t.Fatal("lighthouse did not stop")
		}
		response, e := a.api.GetInfoConnections(a.ctx, &pb.GetInfoByNameRequest{Name: key})
		if e == nil && response.Success {
			t.Fatal("stopped lighthouse reported healthy")
		}
		if _, e = a.api.GetViewInfo(a.ctx, &pb.NullRequest{}); e != nil {
			t.Fatal("lighthouse failure affected local core")
		}
		t.Log("least-privilege service isolation and lighthouse-down/core-up detection passed")
	}
}
