package engine

import (
	"context"
	JettyNat "core/jetty_nat"
	"crypto/subtle"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"core/core_grpc"
	"core/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthInterceptor gRPC 鉴权拦截器
func AuthInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	// 服务端未配置密钥时必须拒绝：否则「空 == 空」会让任何本机进程都能调用核心接口
	if CorePassKey == "" {
		logger.Sugar.Error("gRPC 拒绝调用：核心未配置通信密钥 (PassKey)")
		return nil, status.Errorf(codes.FailedPrecondition, "核心未配置通信密钥")
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "请求中缺失 Metadata")
	}

	keys := md.Get("x-gullix-key")
	if len(keys) == 0 || keys[0] == "" {
		return nil, status.Errorf(codes.Unauthenticated, "请求中缺失认证密钥")
	}
	clientKey := keys[0]

	if len(clientKey) != len(CorePassKey) || subtle.ConstantTimeCompare([]byte(clientKey), []byte(CorePassKey)) != 1 {
		logger.Sugar.Warnf("gRPC API 拦截: 密钥验证失败 (方法: %s)", info.FullMethod)
		return nil, status.Errorf(codes.Unauthenticated, "非法的调用凭证")
	}

	return handler(ctx, req)
}

// StartGRPCServer 启动核心引擎的常驻 gRPC 监听循环
func StartGRPCServer(ctx context.Context, wg *sync.WaitGroup, core *JettyNat.NatInfoManager, addr string, certificatePath ...string) error {
	if CorePassKey == "" {
		err := errors.New("核心通信密钥为空，拒绝启动 gRPC 服务（请在 config/core.ini 配置 PassKey）")
		logger.Sugar.Error(err)
		return err
	}

	cert, err := generateMemoryTLSCert()
	if err != nil {
		logger.Sugar.Errorf("生成本地安全证书失败: %v", err)
		return err
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Sugar.Errorf("监听地址失败 %s: %v", addr, err)
		return fmt.Errorf("gRPC 监听 %s 失败: %w", addr, err)
	}
	// A duplicate launch must not replace the running core's certificate.
	if len(certificatePath) > 0 {
		data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
		if err := writeControlCertificate(certificatePath[0], data); err != nil {
			_ = lis.Close()
			return fmt.Errorf("export control certificate: %w", err)
		}
	}
	creds := credentials.NewServerTLSFromCert(&cert)

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.ChainStreamInterceptor(StreamAuthInterceptor),
		grpc.ChainUnaryInterceptor(
			RecoveryInterceptor,
			AuthInterceptor,
		),
	)

	coreServer := NewCoreGrpcServer(core)
	coreServer.shutdown = shutdownCore
	core_grpc.RegisterCoreEngineServer(grpcServer, coreServer)

	logger.Sugar.Infof("核心 gRPC 监听引擎已启动 (安全模式)，正在监听: %s", lis.Addr())
	wg.Go(func() {
		<-ctx.Done()
		done := make(chan struct{})
		go func() { grpcServer.GracefulStop(); close(done) }()
		select {
		case <-done:
		case <-time.After(500 * time.Millisecond):
			grpcServer.Stop()
		}
		coreServer.Close()
		logger.Sugar.Infof("核心 gRPC 监听引擎已退出，Addr: %s", addr)
	})

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			logger.Sugar.Errorf("gRPC 服务器异常退出 (%s): %v", lis.Addr(), err)
		}
	}()
	return nil
}

func writeControlCertificate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".control-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// RecoveryInterceptor 全局崩溃恢复拦截器
func RecoveryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Sugar.Errorf("gRPC 致命崩溃被拦截 [%s]: %v", info.FullMethod, r)
			err = status.Errorf(codes.Internal, "核心引擎内部处理崩溃: %v", r)
		}
	}()
	return handler(ctx, req)
}
