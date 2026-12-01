package JettyNat

import (
	"context"
	"core/jetty_grpc"
	"core/logger"

	"errors"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"net"
	"net/netip"
	"time"
	"uuid"
)

func (m *NatInfoManager) relayProtocolAllowed(info *Info) bool {
	if info == nil {
		return false
	}
	key := info.GetPubKey()
	if m.Config.Lighthouse.Serve {
		return m.relayController != nil && !m.Config.federationPeer(key) &&
			(m.Config.Lighthouse.CommunityRelay || m.Config.managedRelayEnabled())
	}
	return !m.Config.IsDiscoveryPeer(key) || m.Config.isManagedRelayPeer(key)
}

func mRelayPeer(j *jettyControlServer) bool {
	m := GetManager()
	return m != nil && m.relayProtocolAllowed(j.info) && m.currentOnlinePeer(j.info)
}

func (m *NatInfoManager) relayTarget(key string) *Info {
	peer, _ := m.GetInfoByPubKey(key)
	if m.currentOnlinePeer(peer) {
		return peer
	}
	return m.ipv6Peer(key)
}

func relayLoopback(s string) bool {
	addr, err := netip.ParseAddrPort(s)
	return err == nil && addr.Addr() == netip.MustParseAddr("127.0.0.1") && addr.Port() != 0
}

func (f *relayForward) ToJtDTO() *jetty_grpc.ForwardServer {
	return &jetty_grpc.ForwardServer{
		Name:  f.Name,
		LAddr: f.Info.LAddr,
		RAddr: f.Info.RAddr,
		Proto: f.Info.Proto,
	}
}

func (j *jettyControlServer) StartForward(c context.Context, r *jetty_grpc.ForwardRequest) (*jetty_grpc.ForwardRespown, error) {
	if j.info == nil || j.info.ctx == nil || r == nil || r.Forward == nil {
		return nil, errors.New("无效的转发请求")
	}
	info := j.info
	info.forwardSetupMu.Lock()
	defer info.forwardSetupMu.Unlock()
	setupCtx, stopSetup := context.WithTimeout(c, 5*time.Second)
	defer stopSetup()
	stopNode := context.AfterFunc(info.ctx, stopSetup)
	defer stopNode()
	if err := c.Err(); err != nil {
		return nil, err
	}
	if err := info.ctx.Err(); err != nil {
		return nil, err
	}
	if !mRelayPeer(j) || len(r.ForwardId) > 128 || len(r.Forward.Name) > 256 || r.Forward.Proto != "udp" || r.Forward.RAddr != "127.0.0.1:0" || !relayLoopback(r.Forward.LAddr) {
		return nil, errors.New("仅允许受信节点建立本机回环 UDP 中继")
	}
	ctx, cancel := context.WithCancel(j.info.ctx)
	m := GetManager()
	managed := m.Config.Lighthouse.Serve
	if managed {
		info.mu.Lock()
		current := len(info.relayForwards)
		info.mu.Unlock()
		if current >= 8 || !m.relayController.acquire(ctx) {
			cancel()
			return nil, status.Error(codes.ResourceExhausted, "中继服务会话已达上限")
		}
	}
	committed := false
	defer func() {
		if !committed {
			cancel()
		}
	}()
	fInfo := ForwardInfo{
		LAddr: r.Forward.LAddr,
		RAddr: r.Forward.RAddr,
		Proto: r.Forward.Proto,
	}
	f := &relayForward{
		Target:        j.info,
		Name:          r.Forward.Name,
		Master:        true,
		Info:          fInfo,
		cancel:        cancel,
		ctx:           ctx,
		managedSource: managed,
	}
	logger.Sugar.Debug(f.forwardLog("收到启用请求"))
	id := r.ForwardId
	if id == "" {
		id = uuid.New().String()
	}
	if until, stopped := info.stoppedForwards[id]; stopped && time.Now().Before(until) {
		return nil, errors.New("转发已取消")
	}
	if _, exists := info.getRelayForward(id); exists {
		return nil, errors.New("转发 ID 已存在")
	}
	f.UUID = id
	var run func()
	var listener io.Closer

	if f.Info.Proto == "tcp" {
		ln, err := (&net.ListenConfig{}).Listen(setupCtx, "tcp", f.Info.RAddr)
		if err != nil {
			logger.Sugar.Errorf("%s | 原因=%v", f.forwardLog("监听失败"), err)
			return nil, err
		}
		f.Info.RAddr = ln.Addr().String()
		listener = ln
		run = func() { f.runTCPMaster(info, ln) }
	} else if f.Info.Proto == "udp" {
		packetConn, err := (&net.ListenConfig{}).ListenPacket(setupCtx, "udp", f.Info.RAddr)
		if err != nil {
			logger.Sugar.Errorf("%s | 原因=%v", f.forwardLog("监听失败"), err)
			return nil, err
		}
		udpLn := packetConn.(*net.UDPConn)
		f.Info.RAddr = udpLn.LocalAddr().String()
		listener = udpLn
		run = func() { f.runUDPMaster(info, udpLn) }
	}
	if err := c.Err(); err != nil {
		_ = listener.Close()
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		_ = listener.Close()
		return nil, err
	}
	info.setRelayForward(id, f)
	committed = true
	if managed {
		timer := time.AfterFunc(15*time.Second, f.expirePending)
		context.AfterFunc(ctx, func() { timer.Stop() })
	}
	info.forwardWorkers.Add(2)
	go func() {
		defer info.forwardWorkers.Done()
		defer f.Stop()
		run()
	}()
	go func() {
		defer info.forwardWorkers.Done()
		<-ctx.Done()
		_ = listener.Close()
		f.Stop()
		logger.Sugar.Info(f.forwardLog("已停止"))
	}()
	logger.Sugar.Info(f.forwardLog("已启用"))

	return &jetty_grpc.ForwardRespown{ForwardId: []byte(id), RAddr: f.Info.RAddr}, nil
}

func (j *jettyControlServer) ForwardStream(c context.Context, r *jetty_grpc.ForwardStreamRequest) (*jetty_grpc.BaseRespown, error) {
	if !mRelayPeer(j) || r == nil {
		return nil, errors.New("无效的数据流请求")
	}
	info := j.info

	f, ok := info.getRelayForward(r.ForwardId)
	if !ok || f.Master {
		return nil, errors.New("数据流只能使用已建立的目标侧转发")
	}

	setupCtx, cancel := context.WithCancel(c)
	defer cancel()
	stop := context.AfterFunc(f.context(), cancel)
	defer stop()
	stream, err := info.getDataStream(setupCtx, r.StreamID)
	if err != nil {
		return nil, err
	}

	// Initialize the destination synchronously, then let RunCustomer hand off
	// data copying to background workers before acknowledging this RPC.
	if err := f.runCustomer(setupCtx, stream); err != nil {
		return nil, fmt.Errorf("初始化转发目标失败: %w", err)
	}

	return &jetty_grpc.BaseRespown{Success: true}, nil
}

func (j *jettyControlServer) ToRelayRequest(c context.Context, r *jetty_grpc.RelayRequest) (*jetty_grpc.BaseRespown, error) {
	if r == nil || !mRelayPeer(j) {
		return nil, errors.New("无效中继请求")
	}
	m := GetManager()
	if m == nil || m.Config == nil {
		return nil, errors.New("节点管理器未初始化")
	}
	source := j.info.GetPubKey()
	if source == "" || !m.currentOnlinePeer(j.info) {
		return nil, errors.New("中继请求必须来自在线节点")
	}
	if r.FromPubKey != "" && r.FromPubKey != source {
		return nil, errors.New("中继请求的源节点身份不匹配")
	}
	managed := m.Config.Lighthouse.Serve
	if m.Config.IsDiscoveryPeer(source) || !isAutoConnPubKey(r.ToPubKey) || m.Config.federationPeer(r.ToPubKey) || m.Config.IsDiscoveryPeer(r.ToPubKey) {
		return nil, errors.New("中继源或目标身份无效")
	}
	info := m.relayTarget(r.ToPubKey)
	if (r.RequireDirect || managed) && (!directOnlinePeer(j.info) || !directOnlinePeer(info) || info == j.info) {
		return nil, errors.New("自动中继只允许两端均为在线直连节点")
	}
	if !m.currentOnlinePeer(info) {
		err := m.toPubKeyConnect(c, r.ToPubKey, false)
		if err != nil {
			return &jetty_grpc.BaseRespown{Success: false}, fmt.Errorf("中继未成功连接请求目标: %s", err)
		}
		info = m.relayTarget(r.ToPubKey)
		if !m.currentOnlinePeer(info) {
			return nil, errors.New("中继无效目标")
		}
	}
	if info == j.info {
		return nil, errors.New("中继源节点和目标节点不能相同")
	}
	f, ok := j.info.getRelayForward(r.ForwardId)
	if !ok || !f.Master {
		return nil, fmt.Errorf("未找到转发: %s", r.ForwardId)
	}
	setupCtx, cancel := context.WithCancel(c)
	defer cancel()
	stop := context.AfterFunc(f.context(), cancel)
	defer stop()

	if f.Info.Proto != "udp" {
		return nil, errors.New("中继连接需要 UDP 转发")
	}
	// Charge both directions on the source leg once. All relays opened by
	// this authenticated device share its budget on this server.
	completed := false
	if managed {
		if !f.claimManagedSource() {
			return nil, errors.New("中继入口已使用或已关闭")
		}
		defer func() {
			if !completed {
				f.Stop()
			}
		}()
		if m.Config.Lighthouse.CommunityRelay {
			f.setRelayBandwidth(m.relayController.localLimiter(f.context(), source, m.Config.Lighthouse.RelayOwnerKeys))
		} else {
			meter, err := m.relayController.open(setupCtx, f.context(), source, r.ToPubKey)
			if err != nil {
				return nil, err
			}
			f.bandwidthMu.Lock()
			f.meter = meter
			f.bandwidthMu.Unlock()
		}
	} else {
		f.setRelayBandwidth(j.info.relayBandwidthForPeer())
	}
	forward := &relayForward{
		Name: fmt.Sprintf("%s-relay->%s", m.Config.Key.PublicKey, r.ToPubKey),
		Info: ForwardInfo{
			LAddr: f.Info.RAddr,
			RAddr: "127.0.0.1:0",
			Proto: "udp",
		},
	}
	id, err := info.startForward(setupCtx, forward)
	if err != nil {
		return nil, fmt.Errorf("向目标开启中继失败: %s", err)
	}
	// 两段中继共同拥有一条逻辑链路；任意一段结束都回收另一段及两端索引。
	j.info.forwardWorkers.Add(1)
	go func() {
		defer j.info.forwardWorkers.Done()
		select {
		case <-f.context().Done():
		case <-forward.context().Done():
		}
		m.forgetRelaySession(forward)
		f.Stop()
		forward.Stop()
		_ = info.requestStopForward(id)
		_ = j.info.requestStopForward(f.UUID)
	}()

	response, err := info.grpcClient.RelayConnectIncoming(setupCtx, &jetty_grpc.RelayConnectIncomingRequest{ForwardId: id, SourcePubKey: source})
	if err == nil && (response == nil || !response.Success) {
		err = errors.New("目标未确认中继连接")
	}
	if err != nil {
		info.stopRemoteForward(id)
		if peerDenied(err) {
			return nil, status.Error(codes.PermissionDenied, ErrPeerDenied.Error())
		}
		return nil, fmt.Errorf("目标出错: %w", err)
	}
	if !m.recordRelaySession(relaySession{source: source, target: info.GetPubKey(), sourceLeg: f, targetLeg: forward}) {
		return nil, errors.New("中继转发已关闭")
	}

	completed = true
	return &jetty_grpc.BaseRespown{Success: true}, nil
}

func (j *jettyControlServer) RelayConnectIncoming(c context.Context, r *jetty_grpc.RelayConnectIncomingRequest) (*jetty_grpc.BaseRespown, error) {
	if !mRelayPeer(j) || r == nil {
		return nil, errors.New("无效中继请求")
	}
	m := GetManager()
	via := j.info.GetPubKey()
	if m == nil || m.Config.Lighthouse.Serve || !m.currentOnlinePeer(j.info) || via == "" || !isAutoConnPubKey(r.SourcePubKey) {
		return nil, errors.New("中继请求必须来自在线节点")
	}
	f, ok := j.info.getRelayForward(r.ForwardId)
	if !ok || !f.Master {
		return nil, fmt.Errorf("未找到对应转发: %s", r.ForwardId)
	}

	addr, err := net.ResolveUDPAddr("udp", f.Info.RAddr)
	if err != nil {
		return nil, fmt.Errorf("RAddr %s 出错: %s", f.Info.RAddr, err)
	}

	_, err = m.dialAndRegister(c, addr, &relayPath{peer: r.SourcePubKey, via: via, forward: f})
	if err != nil {
		if peerDenied(err) {
			return nil, status.Error(codes.PermissionDenied, ErrPeerDenied.Error())
		}
		return nil, fmt.Errorf("连接失败: %w", err)
	}

	return &jetty_grpc.BaseRespown{Success: true}, nil
}
