package engine

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"testing"
)

func TestStreamAuthentication(t *testing.T) {
	old := CorePassKey
	defer func() { CorePassKey = old }()
	for _, tc := range []struct {
		name, server string
		keys         []string
		want         codes.Code
	}{
		{"empty server", "", nil, codes.FailedPrecondition}, {"missing", "secret", nil, codes.Unauthenticated}, {"wrong", "secret", []string{"wrong"}, codes.Unauthenticated}, {"duplicate", "secret", []string{"secret", "secret"}, codes.Unauthenticated}, {"accepted", "secret", []string{"secret"}, codes.OK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			CorePassKey = tc.server
			ctx := metadata.NewIncomingContext(context.Background(), metadata.MD{"x-gullix-key": tc.keys})
			if got := status.Code(authenticateStream(ctx)); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
func TestDesktopListenerRejectsExposedPorts(t *testing.T) {
	for _, a := range []string{"0.0.0.0:3000", "192.168.1.2:3000", "127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1", "localhost:bad"} {
		if validateLocalListener(a) == nil {
			t.Fatalf("accepted %s", a)
		}
	}
	for _, a := range []string{"127.0.0.1:3000", "[::1]:3000", "localhost:22"} {
		if err := validateLocalListener(a); err != nil {
			t.Fatal(err)
		}
	}
}
