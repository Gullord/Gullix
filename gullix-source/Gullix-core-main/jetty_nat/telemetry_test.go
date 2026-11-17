package JettyNat

import (
	"fmt"
	"net"
	"strings"
	"testing"
)

func TestConnectionSnapshotUsesActualMethodAndBoundedLists(t *testing.T) {
	master := &Info{PublicKey: strings.Repeat("a", 64), Name: "lighthouse"}
	manager := &NatInfoManager{jetty: map[string]*Info{}}
	for i := 0; i < 30; i++ {
		name := fmt.Sprintf("device-%02d", i)
		manager.jetty[name] = &Info{Name: name, PublicKey: strings.Repeat("b", 64), Status: "Online", Mod: 2, master: master, Addr: &net.UDPAddr{IP: net.ParseIP("192.0.2.1"), Port: 9000}, Forwards: map[string]*Forward{}}
	}
	manager.jetty["offline"] = &Info{Name: "offline", Status: "Offline"}
	snapshot := manager.ConnectionSnapshot()
	if len(snapshot.Connections) != 24 || !snapshot.Truncated {
		t.Fatal("unbounded snapshot")
	}
	c := snapshot.Connections[0]
	if c.Method != "quic-hole-punch" || c.ViaKey != master.PublicKey || c.Remote != "192.0.2.1:9000" {
		t.Fatal(c)
	}
}
