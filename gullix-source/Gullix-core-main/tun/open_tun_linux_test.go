//go:build linux && !android

package tun

import (
	"bytes"
	"context"
	"net"
	"os"
	"testing"
	"time"
)

// The caller provides a private network namespace and CAP_NET_ADMIN.
func TestLinuxTunPacket(t *testing.T) {
	if os.Getenv("GULLIX_TEST_LINUX_TUN") != "1" {
		t.Skip("requires an isolated Linux network namespace with TUN")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	device, err := OpenTun(ctx, "", "10.240.49.1", "10.240.49.0/24")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(10, 240, 49, 2), Port: 15490})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	payload := []byte("Gullix ARMv7 TUN packet")
	if _, err := conn.Write(payload); err != nil {
		t.Fatal(err)
	}

	timeout := time.AfterFunc(5*time.Second, func() { _ = device.Close() })
	defer timeout.Stop()
	packet := make([]byte, 1500)
	n, err := device.Read(packet)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(packet[:n], payload) {
		t.Fatalf("unexpected packet from %s: %x", device.Name(), packet[:n])
	}
}
