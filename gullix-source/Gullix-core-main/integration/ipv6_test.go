package integration

import (
	"context"
	pb "core/core_grpc"
	"net"
	"os"
	"testing"
	"time"

	"gopkg.in/ini.v1"
)

func TestDualStackLighthouseIPv6Preference(t *testing.T) {
	binary := os.Getenv("GULLIX_TEST_BINARY")
	if binary == "" {
		t.Skip("set GULLIX_TEST_BINARY for process integration")
	}
	loopback, err := net.ListenPacket("udp6", "[::1]:0")
	if err != nil {
		t.Skip("IPv6 loopback unavailable")
	}
	_ = loopback.Close()
	site := startNode(t, binary, "dual-stack-lighthouse", func(c *ini.File) {
		c.Section("LighthouseConfig").Key("Serve").SetValue("true")
		c.Section("CommonConfig").Key("WhiteListMode").SetValue("false")
	})
	_, port, _ := net.SplitHostPort(site.udp)
	a := startNode(t, binary, "dual-stack-a")
	b := startNode(t, binary, "dual-stack-b")
	for _, n := range []*node{a, b} {
		r, err := n.api.SetDiscoveryPreferences(n.ctx, &pb.DiscoveryPreferences{PreferIPv6: true})
		must(t, r, err)
		r, err = n.api.TrustPeer(n.ctx, &pb.TrustPeerRequest{PublicKey: site.pub, Label: "@lighthouse: dual stack test"})
		must(t, r, err)
		for _, address := range []string{site.udp, net.JoinHostPort("::1", port)} {
			ctx, cancel := context.WithTimeout(n.ctx, 8*time.Second)
			r, err = n.api.Connect(ctx, &pb.ConnectRequest{Target: address, DiscoveryPublicKey: site.pub})
			cancel()
			must(t, r, err)
		}
	}
	for _, pair := range [][2]*node{{a, b}, {b, a}} {
		r, err := pair[0].api.TrustPeer(pair[0].ctx, &pb.TrustPeerRequest{PublicKey: pair[1].pub, Label: "trusted dual-stack peer"})
		must(t, r, err)
	}
	check := func(ipv6 bool) {
		t.Helper()
		ctx, cancel := context.WithTimeout(a.ctx, 16*time.Second)
		defer cancel()
		r, err := a.api.Connect(ctx, &pb.ConnectRequest{Target: b.pub})
		must(t, r, err)
		result, err := a.api.GetAllConnections(ctx, &pb.GetAllConnectionsRequest{})
		if err != nil {
			t.Fatal(err)
		}
		for _, peer := range result.GetList() {
			if peer.GetPublicKey() == b.pub && peer.GetStatus() == "Online" {
				host, _, err := net.SplitHostPort(peer.GetAddr())
				ip := net.ParseIP(host)
				if err != nil || ip == nil || (ip.To4() == nil) != ipv6 {
					t.Fatalf("want IPv6=%v, got %s", ipv6, peer.GetAddr())
				}
				return
			}
		}
		t.Fatal("discovered peer not online")
	}
	check(true)
	r, err := a.api.DisconnectInfoByName(a.ctx, &pb.GetInfoByNameRequest{Name: b.pub})
	must(t, r, err)
	r, err = b.api.SetDiscoveryPreferences(b.ctx, &pb.DiscoveryPreferences{})
	must(t, r, err)
	check(false)
}
