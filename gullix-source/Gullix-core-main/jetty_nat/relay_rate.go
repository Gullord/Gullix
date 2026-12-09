package JettyNat

import (
	"context"
	"sync"
	"time"
)

// Relay bandwidth is capped at 10 MiB/s per authenticated source peer on each
// relay node. The limit is shared across that peer's parallel relay sessions.
const defaultRelayBytesPerSecond int64 = 10 * 1024 * 1024

type relayBandwidthLimiter struct {
	mu             sync.Mutex
	bytesPerSecond int64
	next           time.Time
	unthrottled    chan struct{}
}

func newRelayBandwidthLimiter(bytesPerSecond int64) *relayBandwidthLimiter {
	if bytesPerSecond < 1 {
		bytesPerSecond = defaultRelayBytesPerSecond
	}
	return &relayBandwidthLimiter{bytesPerSecond: bytesPerSecond, unthrottled: make(chan struct{})}
}

func (l *relayBandwidthLimiter) setRate(rate int64) {
	l.mu.Lock()
	if l.bytesPerSecond != rate {
		if l.bytesPerSecond == 0 {
			l.unthrottled = make(chan struct{})
		}
		l.bytesPerSecond = rate
		if rate == 0 {
			l.next = time.Time{}
			close(l.unthrottled)
		}
	}
	l.mu.Unlock()
}

// WaitN reserves a small write slot in the shared average-rate schedule.
func (l *relayBandwidthLimiter) WaitN(ctx context.Context, size int64) error {
	if size <= 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		now := time.Now()
		l.mu.Lock()
		if l.bytesPerSecond == 0 {
			l.mu.Unlock()
			return nil
		}
		previous := l.next
		start := now
		if previous.After(start) {
			start = previous
		}
		interval := time.Duration(float64(size) / float64(l.bytesPerSecond) * float64(time.Second))
		if interval < time.Nanosecond {
			interval = time.Nanosecond
		}
		if deadline, ok := ctx.Deadline(); ok && !start.Before(deadline) {
			l.mu.Unlock()
			return context.DeadlineExceeded
		}
		l.next = start.Add(interval)
		reservedUntil, unthrottled := l.next, l.unthrottled
		l.mu.Unlock()
		delay := time.Until(start)
		if delay <= 0 {
			return nil
		}
		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
			return nil
		case <-unthrottled:
			timer.Stop()
		case <-ctx.Done():
			timer.Stop()
			l.mu.Lock()
			if l.unthrottled == unthrottled && l.next.Equal(reservedUntil) {
				l.next = previous
			}
			l.mu.Unlock()
			return ctx.Err()
		}
	}
}
