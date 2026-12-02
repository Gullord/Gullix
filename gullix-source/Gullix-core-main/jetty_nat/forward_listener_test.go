package JettyNat

import "testing"

func TestForwardListenAddress(t *testing.T) {
	for input, want := range map[string]string{
		"0.0.0.0:15000":      "0.0.0.0:15000",
		"192.168.1.2:8888":   "192.168.1.2:8888",
		"[::]:15000":         "[::]:15000",
		" [fd00::2]:065535 ": "[fd00::2]:65535",
		"localhost:80":       "127.0.0.1:80",
	} {
		if actual, ok := ForwardListenAddress(input); !ok || actual != want {
			t.Errorf("ForwardListenAddress(%q) = %q, %v; want %q, true", input, actual, ok, want)
		}
	}
	for _, input := range []string{"::1:8080", "0.0.0.0:0", "0.0.0.0:65536", "[192.168.1.2]:80", "router.local:80", ":15000"} {
		if _, ok := ForwardListenAddress(input); ok {
			t.Errorf("ForwardListenAddress unexpectedly accepted %q", input)
		}
	}
}
