package tui

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	pb "core/core_grpc"
)

type update struct {
	client *control
	value  any
}

type connectionState struct{ problem message }
type activityMessage struct {
	level string
	text  message
}
type rateSample struct{ up, down uint64 }
type approvalState struct {
	pipe  *approvalPipe
	event *pb.ConnEvent
}

type approvalRequest struct {
	decision *pb.Decision
	sent     chan error
}
type approvalPipe struct {
	ctx      context.Context
	requests chan approvalRequest
}

func (p *approvalPipe) decide(ctx context.Context, d *pb.Decision) error {
	if p == nil {
		return tr("审批通道尚未就绪", "The approval channel is not ready")
	}
	req := approvalRequest{d, make(chan error, 1)}
	select {
	case p.requests <- req:
	case <-p.ctx.Done():
		return tr("审批已关闭", "The approval channel was closed")
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-req.sent:
		return err
	case <-p.ctx.Done():
		return tr("审批已关闭", "The approval channel was closed")
	case <-ctx.Done():
		return ctx.Err()
	}
}

func post(ctx context.Context, out chan<- update, client *control, value any) {
	select {
	case out <- update{client, value}:
	case <-ctx.Done():
	}
}

func watchCore(ctx context.Context, dir string, refresh <-chan struct{}, out chan<- update) {
	var lastProblem string
	for ctx.Err() == nil {
		session, cancel := context.WithCancel(ctx)
		client, _, err := openControl(session, dir)
		if err == nil {
			lastProblem = ""
			post(ctx, out, client, connectionState{})
			err = watchSession(session, cancel, client, dir, refresh, out)
			_ = client.conn.Close()
		}
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil && err.Error() != lastProblem {
			lastProblem = err.Error()
			post(ctx, out, nil, connectionState{rpcMessage(err)})
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
		case <-refresh:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func watchSession(ctx context.Context, cancel context.CancelFunc, c *control, dir string, refresh <-chan struct{}, out chan<- update) error {
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	wake := make(chan struct{}, 1)
	notify := func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	req := &pb.SubscribeConnectRequest{}
	workers.Go(func() {
		receive(ctx, func(ctx context.Context) (receiver[pb.CurrentSpeedMsg], error) {
			return c.SubscribeCurrentSpeed(ctx, req)
		}, func(s *pb.CurrentSpeedMsg) {
			// Rates are replaceable. Never make the terminal replay an event backlog.
			select {
			case out <- update{c, rateSample{s.GetUp(), s.GetDown()}}:
			default:
			}
		})
	})
	workers.Go(func() {
		receive(ctx, func(ctx context.Context) (receiver[pb.CoreMsg], error) { return c.SubscribeCoreMsg(ctx, req) }, func(m *pb.CoreMsg) {
			level := "INFO"
			if m.GetLevel() < 0 || m.GetLevel() >= 2 {
				level = "WARN"
			}
			post(ctx, out, c, activityMessage{level, literal(m.GetMessage())})
		})
	})
	workers.Go(func() {
		receive(ctx, func(ctx context.Context) (receiver[pb.InfoConnected], error) { return c.SubscribeConnect(ctx, req) }, func(e *pb.InfoConnected) {
			verb := tr("设备已断开 · %s", "Device disconnected · %s", e.GetInfo().GetName())
			if e.GetIsConnect() {
				verb = tr("设备已连接 · %s", "Device connected · %s", e.GetInfo().GetName())
			}
			post(ctx, out, c, activityMessage{"PEER", verb})
			notify()
		})
	})
	workers.Go(func() {
		receive(ctx, func(ctx context.Context) (receiver[pb.NewForwardMsg], error) { return c.SubscribeForward(ctx, req) }, func(e *pb.NewForwardMsg) {
			verb := tr("映射已停止 · %s", "Mapping stopped · %s", e.GetForward().GetName())
			if e.GetIsStart() {
				verb = tr("映射已开启 · %s", "Mapping started · %s", e.GetForward().GetName())
			}
			post(ctx, out, c, activityMessage{"FWD", verb})
			notify()
		})
	})
	workers.Go(func() {
		for ctx.Err() == nil {
			c.watchApprovals(ctx, out)
			post(ctx, out, c, approvalState{})
			waitRetry(ctx)
		}
	})

	poll := time.NewTicker(2 * time.Second)
	defer poll.Stop()
	for ctx.Err() == nil {
		s, err := c.snapshot(ctx, dir)
		if err != nil {
			return err
		}
		post(ctx, out, c, s)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-poll.C:
		case <-refresh:
		case <-wake:
			// Coalesce bursts so peer and forward events use a single refresh.
			timer := time.NewTimer(200 * time.Millisecond)
			select {
			case <-ctx.Done():
			case <-timer.C:
			}
			timer.Stop()
		}
	}
	return ctx.Err()
}

type receiver[T any] interface{ Recv() (*T, error) }

func receive[T any](ctx context.Context, open func(context.Context) (receiver[T], error), handle func(*T)) {
	for ctx.Err() == nil {
		stream, err := open(ctx)
		for err == nil {
			var event *T
			event, err = stream.Recv()
			if err == nil {
				handle(event)
			}
		}
		waitRetry(ctx)
	}
}

func waitRetry(ctx context.Context) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func (c *control) watchApprovals(ctx context.Context, out chan<- update) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := c.BindConnectEvent(ctx)
	if err != nil {
		return
	}
	if _, err := stream.Header(); err != nil {
		return
	}
	pipe := &approvalPipe{ctx, make(chan approvalRequest)}
	post(ctx, out, c, approvalState{pipe: pipe})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case req := <-pipe.requests:
				err := stream.Send(req.decision)
				if errors.Is(err, io.EOF) {
					err = tr("核心已关闭审批通道", "The core closed the approval channel")
				}
				req.sent <- err
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()
	defer func() { cancel(); <-done }()
	for {
		event, err := stream.Recv()
		if err != nil {
			return
		}
		post(ctx, out, c, approvalState{pipe, event})
	}
}
