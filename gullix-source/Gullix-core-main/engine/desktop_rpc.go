package engine

import (
	"context"
	"core/core_grpc"
	JettyNat "core/jetty_nat"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"net"
	"strconv"
)

func (s *CoreGrpcServer) GetMyForwardServers(context.Context, *core_grpc.NullRequest) (*core_grpc.GetInfoForwardsResponse, error) {
	list := s.coreMgr.GetMyForwardServers()
	out := &core_grpc.GetInfoForwardsResponse{Success: true}
	for _, v := range list {
		out.List = append(out.List, v.DTO())
	}
	return out, nil
}
func validateLocalListener(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return status.Error(codes.InvalidArgument, "请输入本地地址和端口")
	}
	ip := net.ParseIP(host)
	p, e := strconv.Atoi(port)
	if (host != "localhost" && (ip == nil || !ip.IsLoopback())) || e != nil || p < 1 || p > 65535 {
		return status.Error(codes.InvalidArgument, "访问端口必须绑定本机回环地址，端口范围 1–65535")
	}
	return nil
}
func (s *CoreGrpcServer) OpenForward(ctx context.Context, r *core_grpc.OpenForwardRequest) (*core_grpc.BaseResponse, error) {
	if err := validateLocalListener(r.ListenAddr); err != nil {
		return nil, err
	}
	info, ok := s.coreMgr.GetByName(r.TargetName)
	if !ok {
		return nil, status.Error(codes.NotFound, "设备不存在")
	}
	success, err := info.SendOpenForwardName(r.ForwardName, r.ListenAddr)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	return &core_grpc.BaseResponse{Success: success}, nil
}
func (s *CoreGrpcServer) TrustPeer(ctx context.Context, r *core_grpc.TrustPeerRequest) (*core_grpc.BaseResponse, error) {
	if err := s.coreMgr.GetConfig().TrustPeer(r.PublicKey, r.Label, r.Remove); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &core_grpc.BaseResponse{Success: true}, nil
}
func (s *CoreGrpcServer) UpdateConfig(ctx context.Context, r *core_grpc.UpdateConfigRequest) (*core_grpc.BaseResponse, error) {
	if r.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少配置")
	}
	// Desktop v1 permits device-name changes only, rather than silently ignoring fields.
	current := s.coreMgr.GetConfig().DTO()
	candidate := proto.Clone(r.Data).(*core_grpc.AppConfigDTO)
	candidateName := candidate.Name
	candidate.Name = current.Name
	defer func() { candidate.Name = candidateName }()
	if !proto.Equal(candidate, current) {
		return nil, status.Error(codes.InvalidArgument, "此版本仅支持修改设备名称；其他配置请关闭核心后编辑配置文件")
	}
	if err := JettyNat.SaveDesktopName(candidateName); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &core_grpc.BaseResponse{Success: true, Message: "已保存，重启核心后生效"}, nil
}
