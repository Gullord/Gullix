/*
   Copyright (C) 2026  X140J

   This program is free software: you can redistribute it and/or modify
   it under the terms of the GNU Affero General Public License as published by
   the Free Software Foundation, either version 3 of the License, or
   (at your option) any later version.

   This program is distributed in the hope that it will be useful,
   but WITHOUT ANY WARRANTY; without even the implied warranty of
   MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
   GNU Affero General Public License for more details.

   You should have received a copy of the GNU Affero General Public License
   along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

package JettyNat

import (
	"context"
	"core/jetty_grpc"
	"core/logger"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
	"uuid"
)

type relayForward struct {
	UUID          string
	Target        *Info
	Name          string
	Master        bool
	Info          ForwardInfo
	cancel        context.CancelFunc
	ctx           context.Context
	relayIngress  *relayIngress
	bandwidthMu   sync.RWMutex
	bandwidth     *relayBandwidthLimiter
	managedSource bool
	claimed       bool
	meter         *managedRelayMeter
}

func (f *relayForward) setRelayBandwidth(limiter *relayBandwidthLimiter) {
	f.bandwidthMu.Lock()
	f.bandwidth = limiter
	f.bandwidthMu.Unlock()
}

func (f *relayForward) waitRelayBandwidth(ctx context.Context, size int) error {
	f.bandwidthMu.RLock()
	limiter := f.bandwidth
	f.bandwidthMu.RUnlock()
	if limiter == nil || size <= 0 {
		return nil
	}
	return limiter.WaitN(ctx, int64(size))
}

func (f *relayForward) claimManagedSource() bool {
	f.bandwidthMu.Lock()
	defer f.bandwidthMu.Unlock()
	if !f.managedSource || f.claimed || f.context().Err() != nil {
		return false
	}
	f.claimed = true
	return true
}

func (f *relayForward) expirePending() {
	f.bandwidthMu.Lock()
	defer f.bandwidthMu.Unlock()
	if !f.claimed {
		f.cancel()
	}
}

func (f *relayForward) writeRelayDatagram(size int, write func(time.Time) error) error {
	f.bandwidthMu.RLock()
	meter := f.meter
	limiter := f.bandwidth
	f.bandwidthMu.RUnlock()
	if meter != nil {
		return meter.send(f.context(), size, write)
	}
	if f.managedSource && limiter == nil {
		return errors.New("中继尚未获得流量授权")
	}
	if limiter != nil {
		if err := limiter.WaitN(f.context(), int64(size)); err != nil {
			return err
		}
	}
	return write(time.Now().Add(UDPIdleTimeout))
}

// forwardLog 标明地址所在节点：RAddr 是监听端入口，LAddr 是目标端服务。
func (f *relayForward) forwardLog(event string) string {
	role, listenSide, destinationSide := "目标端", "对端", "本端"
	if f.Master {
		role, listenSide, destinationSide = "监听端", "本端", "对端"
	}
	peer := "未知节点"
	if f.Target != nil {
		if name := f.Target.GetName(); name != "" {
			peer = name
		}
	}
	name, id, proto := f.Name, f.UUID, strings.ToUpper(f.Info.Proto)
	if name == "" {
		name = "未命名"
	}
	if id == "" {
		id = "待分配"
	}
	if proto == "" {
		proto = "未知协议"
	}
	return fmt.Sprintf("[relayForward][%s][%s] %s | 名称=%q | 对端=%q | ID=%q | 监听(%s)=%s => 目标(%s)=%s",
		proto, role, event, name, peer, id, listenSide, f.Info.RAddr, destinationSide, f.Info.LAddr)
}

func (info *Info) startForward(ctx context.Context, data *relayForward) (string, error) {
	if data == nil || info.ctx == nil || info.grpcClient == nil {
		return "", errors.New("转发参数或节点未初始化")
	}
	data.ctx, data.cancel = context.WithCancel(info.ctx)
	data.Target = info
	data.UUID = uuid.New().String()
	// 在对端开始接收流量前发布不可变的临时记录。最终地址通过新记录发布，
	// 避免更新地址时与已进入的反向 ForwardStream 竞争。
	pending := &relayForward{UUID: data.UUID, Target: info, Name: data.Name, Master: data.Master,
		Info: data.Info, ctx: data.ctx, cancel: data.cancel, relayIngress: data.relayIngress}
	info.setRelayForward(pending.UUID, pending)
	defer pending.StopRegistration()
	setupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	stop := context.AfterFunc(data.ctx, cancel)
	defer stop()
	r, err := info.grpcClient.StartForward(setupCtx, &jetty_grpc.ForwardRequest{Forward: data.ToJtDTO(), ForwardId: data.UUID})
	if err != nil {
		logger.Sugar.Errorf("%s | 原因=%v", data.forwardLog("启用失败"), err)
		data.Stop()
		info.stopRemoteForward(data.UUID)
		return "", err
	}
	if r == nil || len(r.ForwardId) == 0 {
		logger.Sugar.Errorf("%s | 原因=对端未返回转发 ID", data.forwardLog("启用失败"))
		data.Stop()
		info.stopRemoteForward(data.UUID)
		return "", errors.New("未返回转发 ID")
	}

	uid := string(r.ForwardId)
	if r.RAddr != "" {
		data.Info.RAddr = r.RAddr
	}
	info.forwardSetupMu.Lock()
	if until := info.stoppedForwards[uid]; time.Now().Before(until) {
		data.cancel()
	}
	if err := ctx.Err(); err != nil || data.ctx.Err() != nil {
		info.forwardSetupMu.Unlock()
		data.Stop()
		info.stopRemoteForward(uid)
		if err != nil {
			return "", err
		}
		return "", data.ctx.Err()
	}
	info.setRelayForward(uid, data)
	info.forwardSetupMu.Unlock()
	logger.Sugar.Info(data.forwardLog("已启用"))
	info.forwardWorkers.Add(1)
	go func() {
		defer info.forwardWorkers.Done()
		<-data.ctx.Done()
		data.Stop()
	}()

	return uid, nil
}

func (f *relayForward) context() context.Context {
	if f.ctx != nil {
		return f.ctx
	}
	return context.Background()
}

func (f *relayForward) runCustomer(ctx context.Context, stream *quic.Stream) error {
	logger.Sugar.Debugf("%s | 流ID=%d", f.forwardLog("接入数据流"), stream.StreamID())
	if err := ctx.Err(); err != nil {
		abortDataStream(stream)
		return err
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}

	if f.Info.Proto == "tcp" {
		rc, err := dialer.DialContext(ctx, "tcp", f.Info.LAddr)
		if err != nil {
			logger.Sugar.Errorf("%s | 流ID=%d | 原因=%v", f.forwardLog("连接目标失败"), stream.StreamID(), err)
			stream.CancelRead(0)
			stream.CancelWrite(0)
			return err
		}
		go f.pipe(stream, rc)

	} else if f.Info.Proto == "udp" {
		rc, err := dialer.DialContext(ctx, "udp", f.Info.LAddr)
		if err != nil {
			logger.Sugar.Errorf("%s | 流ID=%d | 原因=%v", f.forwardLog("连接目标失败"), stream.StreamID(), err)
			stream.CancelRead(0)
			stream.CancelWrite(0)
			return err
		}
		udp := rc.(*net.UDPConn)
		if f.relayIngress == nil {
			go f.runUDPCustomer(stream, udp)
		} else {
			// Associate the exact source endpoint before any QUIC packet reaches the listener.
			unregister := f.relayIngress.register(udp.LocalAddr(), f)
			go func() {
				defer unregister()
				f.runUDPCustomer(stream, udp)
			}()
		}
	} else {
		logger.Sugar.Errorf("%s | 流ID=%d", f.forwardLog("不支持的转发协议"), stream.StreamID())
		stream.CancelRead(0)
		stream.CancelWrite(0)
		return fmt.Errorf("unsupported forwarding protocol: %s", f.Info.Proto)
	}
	return nil
}

func (f *relayForward) runTCPMaster(info *Info, ln net.Listener) {
	logger.Sugar.Debug(f.forwardLog("开始监听"))
	stop := context.AfterFunc(f.ctx, func() { _ = ln.Close() })
	defer stop()
	defer ln.Close()
	defer f.Stop()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-f.ctx.Done():
				_ = ln.Close()
				return
			default:
				if errors.Is(err, net.ErrClosed) {
					return
				}
				logger.Sugar.Errorf("%s | 原因=%v", f.forwardLog("接受连接失败"), err)
				continue
			}
		}

		go func() {
			closeConn := context.AfterFunc(f.ctx, func() { _ = conn.Close() })
			defer closeConn()
			stream, id, err := info.openDataStream(f.ctx)
			if err != nil {
				logger.Sugar.Errorf("%s | 客户端=%s | 原因=%v", f.forwardLog("创建数据流失败"), conn.RemoteAddr(), err)
				_ = conn.Close()
				return
			}

			req, err := info.grpcClient.ForwardStream(f.ctx, &jetty_grpc.ForwardStreamRequest{StreamID: id, ForwardId: f.UUID})
			if err != nil || req == nil || !req.Success {
				if err == nil {
					err = errors.New("对端未确认数据流")
				}
				logger.Sugar.Errorf("%s | 客户端=%s | 流ID=%d | 原因=%v", f.forwardLog("建立转发会话失败"), conn.RemoteAddr(), id, err)
				_ = conn.Close()
				abortDataStream(stream)
				return
			}

			f.pipe(stream, conn)
		}()
	}
}

func (f *relayForward) runUDPMaster(info *Info, udpLn *net.UDPConn) {
	logger.Sugar.Debug(f.forwardLog("开始监听"))
	buf := make([]byte, 65535)
	var udpSessions sync.Map
	stop := context.AfterFunc(f.ctx, func() { _ = udpLn.Close() })
	defer stop()
	defer udpLn.Close()
	defer f.Stop()
	defer func() {
		udpSessions.Range(func(_, value any) bool {
			s := value.(*quic.Stream)
			s.CancelRead(0)
			s.CancelWrite(0)
			return true
		})
	}()

	for {
		n, clientAddr, err := udpLn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-f.ctx.Done():
				_ = udpLn.Close()
				return
			default:
				if errors.Is(err, net.ErrClosed) {
					return
				}
				logger.Sugar.Errorf("%s | 原因=%v", f.forwardLog("读取数据报失败"), err)
				continue
			}
		}

		payload := make([]byte, n)
		copy(payload, buf[:n])

		var stream *quic.Stream

		val, ok := udpSessions.Load(clientAddr.String())

		if !ok {
			s, id, err := info.openDataStream(f.ctx)
			if err != nil {
				logger.Sugar.Errorf("%s | 客户端=%s | 原因=%v", f.forwardLog("创建数据流失败"), clientAddr, err)
				continue
			}
			req, err := info.grpcClient.ForwardStream(f.ctx, &jetty_grpc.ForwardStreamRequest{StreamID: id, ForwardId: f.UUID})
			if err != nil || req == nil || !req.Success {
				if err == nil {
					err = errors.New("对端未确认数据流")
				}
				logger.Sugar.Errorf("%s | 客户端=%s | 流ID=%d | 原因=%v", f.forwardLog("建立转发会话失败"), clientAddr, id, err)
				s.CancelRead(0)
				s.CancelWrite(0)
				continue
			}

			stream = s
			udpSessions.Store(clientAddr.String(), stream)
			stopSession := context.AfterFunc(f.ctx, func() { abortDataStream(s) })

			go func(addr *net.UDPAddr, st *quic.Stream) {
				defer stopSession()
				defer udpSessions.CompareAndDelete(addr.String(), st)
				defer st.CancelRead(0)
				defer st.CancelWrite(0)

				for {
					_ = st.SetReadDeadline(time.Now().Add(UDPIdleTimeout))
					data, err := readUdpFrame(st)
					if err != nil {
						return // Stream 关闭或超时
					}
					err = f.writeRelayDatagram(len(data), func(deadline time.Time) error {
						if f.managedSource {
							_ = udpLn.SetWriteDeadline(deadline)
						}
						_, err := udpLn.WriteToUDP(data, addr)
						return err
					})
					if err != nil {
						if f.managedSource {
							f.Stop()
						}
						return
					}
				}
			}(clientAddr, stream)

		} else {
			stream = val.(*quic.Stream)
		}

		if err := f.writeRelayDatagram(len(payload), func(deadline time.Time) error {
			_ = stream.SetWriteDeadline(deadline)
			return writeUdpFrame(stream, payload)
		}); err != nil {
			if f.managedSource {
				return
			}
			udpSessions.Delete(clientAddr.String())
			stream.CancelRead(0)
			stream.CancelWrite(0)
		}
	}
}

func (f *relayForward) runUDPCustomer(stream *quic.Stream, conn *net.UDPConn) {
	stopForward := context.AfterFunc(f.context(), func() {
		_ = conn.Close()
		abortDataStream(stream)
	})
	defer stopForward()
	stop := context.AfterFunc(stream.Context(), func() {
		_ = conn.Close()
		stream.CancelRead(0)
	})
	defer stop()
	defer conn.Close()
	defer stream.CancelRead(0)
	defer stream.CancelWrite(0)
	go func() {
		defer stream.CancelRead(0)
		defer stream.CancelWrite(0)
		buf := make([]byte, 65535)
		for {
			conn.SetReadDeadline(time.Now().Add(UDPIdleTimeout))
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			if err := f.waitRelayBandwidth(f.context(), n); err != nil {
				return
			}
			stream.SetWriteDeadline(time.Now().Add(UDPIdleTimeout))
			if err := writeUdpFrame(stream, buf[:n]); err != nil {
				return
			}
		}
	}()

	for {
		stream.SetReadDeadline(time.Now().Add(UDPIdleTimeout))
		data, err := readUdpFrame(stream)
		if err != nil {
			return
		}
		if err := f.waitRelayBandwidth(f.context(), len(data)); err != nil {
			return
		}
		if _, err := conn.Write(data); err != nil {
			return
		}
	}
}

func (f *relayForward) pipe(a io.ReadWriteCloser, b io.ReadWriteCloser) {
	done := make(chan error, 2)
	copyDirection := func(dst, src io.ReadWriteCloser) {
		_, err := io.Copy(dst, src)
		if err == nil {
			switch conn := dst.(type) {
			case *quic.Stream:
				err = conn.Close() // 发送 FIN，保留已缓冲的数据。
			case interface{ CloseWrite() error }:
				err = conn.CloseWrite()
			default:
				err = dst.Close()
			}
		}
		done <- err
	}
	go copyDirection(a, b)
	go copyDirection(b, a)
	completed, forced := 0, false
	for completed < 2 && !forced {
		select {
		case err := <-done:
			completed++
			forced = err != nil
		case <-f.context().Done():
			forced = true
		}
	}
	for _, conn := range []io.ReadWriteCloser{a, b} {
		if stream, ok := conn.(*quic.Stream); ok {
			if forced {
				abortDataStream(stream)
			}
		} else {
			_ = conn.Close()
		}
	}
	for completed < 2 {
		<-done
		completed++
	}
}

func (f *relayForward) Stop() {
	if f.cancel != nil {
		f.cancel()
	}
	f.StopRegistration()
}

func (f *relayForward) StopRegistration() {
	if f.Target != nil {
		f.Target.mu.Lock()
		if f.Target.relayForwards[f.UUID] == f {
			delete(f.Target.relayForwards, f.UUID)
		}
		f.Target.mu.Unlock()
	}
}
