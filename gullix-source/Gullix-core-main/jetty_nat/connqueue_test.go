package JettyNat

import (
	"context"
	"errors"
	"testing"
)

func TestConnQueueCounters(t *testing.T) {
	q := New(func(_ context.Context, p Payload) (Verdict, error) {
		return Verdict{Allow: p.ID == "allowed"}, nil
	}, Options{Workers: 1, QueueSize: 1})
	q.Start()
	defer q.Close()
	q.Block("blocked")

	if verdict, err := q.Enqueue(t.Context(), Payload{ID: "allowed"}); err != nil || !verdict.Allow {
		t.Fatalf("allow verdict = %+v, %v", verdict, err)
	}
	if verdict, err := q.Enqueue(t.Context(), Payload{ID: "rejected"}); err != nil || verdict.Allow {
		t.Fatalf("reject verdict = %+v, %v", verdict, err)
	}
	if _, err := q.Enqueue(t.Context(), Payload{ID: "blocked"}); !errors.Is(err, ErrBlocked) {
		t.Fatalf("blocked peer: %v", err)
	}
	if got, want := q.Stats(), (Stats{Received: 3, Passed: 1, Rejected: 1, Blocked: 1}); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}
