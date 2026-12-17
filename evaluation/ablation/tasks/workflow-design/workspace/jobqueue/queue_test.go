package jobqueue

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryThenDead(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	store := &MemStore{Now: clock}
	id, _ := store.Enqueue(ctx, "k", nil, 2)
	calls := 0
	w := &Worker{Store: store, ID: "w1", Now: clock, Handlers: map[string]Handler{
		"k": func(context.Context, *Job) error { calls++; return errors.New("boom") },
	}}
	if ok, err := w.RunOnce(ctx); !ok || err != nil {
		t.Fatalf("first run: %v %v", ok, err)
	}
	if got := store.State(id); got != "ready" {
		t.Fatalf("after first failure: %s", got)
	}
	now = now.Add(time.Minute)
	w.RunOnce(ctx)
	if got := store.State(id); got != "dead" || calls != 2 {
		t.Fatalf("after second failure: %s, calls=%d", got, calls)
	}
}

func TestExpiredLeaseIsRedelivered(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	store := &MemStore{Now: func() time.Time { return now }}
	id, _ := store.Enqueue(ctx, "k", nil, 3)
	if j, _ := store.Lease(ctx, "w1", 5*time.Minute); j == nil || j.ID != id {
		t.Fatal("first lease")
	}
	if j, _ := store.Lease(ctx, "w2", 5*time.Minute); j != nil {
		t.Fatal("leased twice before expiry")
	}
	now = now.Add(5 * time.Minute)
	if j, _ := store.Lease(ctx, "w2", 5*time.Minute); j == nil || j.ID != id {
		t.Fatal("not redelivered after expiry")
	}
}
