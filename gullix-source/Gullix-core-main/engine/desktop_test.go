package engine

import (
	"context"
	"core/core_grpc"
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
func TestDesktopForwardRejectsInvalidListener(t *testing.T) {
	server := &CoreGrpcServer{}
	for _, address := range []string{"127.0.0.1:0", "0.0.0.0:65536", "127.0.0.1", "localhost:bad", "example.com:80", "::1:80"} {
		_, err := server.OpenForward(context.Background(), &core_grpc.OpenForwardRequest{ListenAddr: address})
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("OpenForward address %q: %v", address, err)
		}
	}
}
