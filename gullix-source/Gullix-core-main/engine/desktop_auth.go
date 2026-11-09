package engine

import (
	"context"
	"crypto/subtle"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func StreamAuthInterceptor(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	if err := authenticateStream(stream.Context()); err != nil {
		return err
	}
	return handler(srv, stream)
}
func authenticateStream(ctx context.Context) error {
	if CorePassKey == "" {
		return status.Error(codes.FailedPrecondition, "核心未配置通信密钥")
	}
	md, _ := metadata.FromIncomingContext(ctx)
	keys := md.Get("x-gullix-key")
	if len(keys) != 1 || keys[0] == "" || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(CorePassKey)) != 1 {
		return status.Error(codes.Unauthenticated, "非法的调用凭证")
	}
	return nil
}

var shutdownCore context.CancelFunc

// SetShutdown is called once before accepting local RPCs.
func SetShutdown(cancel context.CancelFunc) { shutdownCore = cancel }
