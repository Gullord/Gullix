package engine

import (
	"context"
	"errors"

	"core/core_grpc"
	JettyNat "core/jetty_nat"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CoreGrpcServer) Connect(ctx context.Context, request *core_grpc.ConnectRequest) (*core_grpc.BaseResponse, error) {
	if request == nil || request.GetTarget() == "" {
		return nil, status.Error(codes.InvalidArgument, "需要设备公钥或地址")
	}
	var err error
	if request.GetDiscoveryPublicKey() != "" {
		err = s.coreMgr.ConnectLighthouse(ctx, request.GetTarget(), request.GetDiscoveryPublicKey())
	} else if request.GetExpectedPeerKey() != "" {
		err = s.coreMgr.ConnectAddressWithFallback(ctx, request.GetTarget(), request.GetExpectedPeerKey())
	} else {
		err = s.coreMgr.Connect(ctx, request.GetTarget())
	}
	if err != nil {
		switch {
		case errors.Is(err, JettyNat.ErrPeerDenied) || status.Code(err) == codes.PermissionDenied:
			return nil, status.Error(codes.PermissionDenied, err.Error())
		case ctx.Err() != nil:
			return nil, status.FromContextError(ctx.Err()).Err()
		case errors.Is(err, JettyNat.ErrPeerNetwork):
			return nil, status.Error(codes.Unavailable, err.Error())
		case errors.Is(err, JettyNat.ErrTargetNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
	}
	return &core_grpc.BaseResponse{Success: true}, nil
}

func (s *CoreGrpcServer) GetDiscoveryPreferences(context.Context, *core_grpc.NullRequest) (*core_grpc.DiscoveryPreferences, error) {
	return &core_grpc.DiscoveryPreferences{PreferIPv6: s.coreMgr.Config.PreferIPv6()}, nil
}

func (s *CoreGrpcServer) SetDiscoveryPreferences(_ context.Context, request *core_grpc.DiscoveryPreferences) (*core_grpc.BaseResponse, error) {
	if request == nil || s.coreMgr.Config.Lighthouse.Serve {
		return nil, status.Error(codes.FailedPrecondition, "当前核心不能修改此设置")
	}
	if err := s.coreMgr.SetPreferIPv6(request.GetPreferIPv6()); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	return &core_grpc.BaseResponse{Success: true}, nil
}

func (s *CoreGrpcServer) GetLocalTopology(ctx context.Context, _ *core_grpc.NullRequest) (*core_grpc.LocalTopology, error) {
	if s.coreMgr.Config.Lighthouse.Serve {
		return nil, status.Error(codes.PermissionDenied, "灯塔不提供设备拓扑查询")
	}
	return s.coreMgr.LocalTopology(ctx)
}
