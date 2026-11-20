package integration

import (
	"context"
	pb "core/core_grpc"
	"os"
	"strings"
	"testing"
	"time"
)

// Exercise public federation with one independent identity registered at each site.
func TestPublicFederatedDiscovery(t *testing.T) {
	binary := os.Getenv("GULLIX_TEST_BINARY")
	primary := strings.Fields(os.Getenv("GULLIX_TEST_PRIMARY"))
	secondary := strings.Fields(os.Getenv("GULLIX_TEST_SECONDARY"))
	if binary == "" || len(primary) != 2 || len(secondary) != 2 {
		t.Skip("set test binary and both lighthouse address/public-key pairs")
	}
	a := startNode(t, binary, "federation-smoke-a")
	b := startNode(t, binary, "federation-smoke-b")
	for index, n := range []*node{a, b} {
		site := [][]string{primary, secondary}[index]
		r, err := n.api.TrustPeer(n.ctx, &pb.TrustPeerRequest{PublicKey: site[1], Label: "@lighthouse: federation smoke"})
		must(t, r, err)
		ctx, cancel := context.WithTimeout(n.ctx, 15*time.Second)
		r, err = n.api.Connect(ctx, &pb.ConnectRequest{Target: site[0], DiscoveryPublicKey: site[1]})
		cancel()
		must(t, r, err)
		t.Logf("registered with site %d", index+1)
	}
	for _, endpoints := range [][2]*node{{a, b}, {b, a}} {
		local, peer := endpoints[0], endpoints[1]
		r, err := local.api.TrustPeer(local.ctx, &pb.TrustPeerRequest{PublicKey: peer.pub, Label: "federated test peer"})
		must(t, r, err)
	}
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	r, err := a.api.Connect(ctx, &pb.ConnectRequest{Target: b.pub})
	must(t, r, err)
	result, err := a.api.GetAllConnections(ctx, &pb.GetAllConnectionsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, peer := range result.GetList() {
		if peer.GetPublicKey() == b.pub && peer.GetStatus() == "Online" {
			return
		}
	}
	t.Fatal("federated device did not come online")
}
