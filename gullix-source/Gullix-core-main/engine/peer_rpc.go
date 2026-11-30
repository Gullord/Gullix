package engine

import (
	"context"
	"strings"

	"core/core_grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CoreGrpcServer) GetPeerBlacklist(context.Context, *core_grpc.NullRequest) (*core_grpc.PeerBlacklist, error) {
	return &core_grpc.PeerBlacklist{Peers: s.coreMgr.GetConfig().PeerBlacklist()}, nil
}

func (s *CoreGrpcServer) SetPeerBlock(_ context.Context, r *core_grpc.SetPeerBlockRequest) (*core_grpc.BaseResponse, error) {
	if s.coreMgr.GetConfig().Lighthouse.Serve {
		return nil, status.Error(codes.PermissionDenied, "灯塔不提供客户端黑名单管理")
	}
	key := strings.ToLower(strings.TrimSpace(r.GetPublicKey()))
	if err := s.coreMgr.SetPeerBlock(key, r.GetLabel(), r.GetRemove(), r.GetTemporary()); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	if !r.GetRemove() && s.queue != nil {
		s.queue.Cancel(key)
	}
	return &core_grpc.BaseResponse{Success: true}, nil
}

func (s *CoreGrpcServer) GetPeerTraffic(_ context.Context, r *core_grpc.PeerTrafficRequest) (*core_grpc.PeerTraffic, error) {
	peer, ok := s.coreMgr.GetInfoByPubKey(r.GetPublicKey())
	if !ok || peer == nil {
		return nil, status.Error(codes.NotFound, "设备连接不存在")
	}
	up, down, loss := peer.TotalTraffic()
	return &core_grpc.PeerTraffic{BytesSent: up, BytesReceived: down, LossRate: loss}, nil
}
