package tunnel

import (
	"context"
	"net"
	"testing"
	"time"
)

type fakeDevice struct{ net.Conn }

func (d fakeDevice) Name() string { return "test" }
func TestPipeCancellationAndRemoteEOFUnblockDevice(t *testing.T) {
	for _, mode := range []string{"cancel", "remote EOF"} {
		t.Run(mode, func(t *testing.T) {
			device, unused := net.Pipe()
			defer unused.Close()
			stream, remote := net.Pipe()
			defer remote.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- Pipe(ctx, fakeDevice{device}, stream) }()
			if mode == "cancel" {
				cancel()
			} else {
				remote.Close()
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("TUN pipe remained blocked after shutdown")
			}
		})
	}
}
