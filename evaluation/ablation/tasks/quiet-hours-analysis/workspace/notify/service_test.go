package notify

import (
	"context"
	"testing"
	"time"

	"example.com/notifier/metrics"
	"example.com/notifier/prefs"
	"example.com/notifier/push"
)

type recorder struct{ sent []string }

func (r *recorder) Send(ctx context.Context, token string, m push.Message) error {
	r.sent = append(r.sent, token)
	return nil
}

func TestSendDefersDuringQuietHours(t *testing.T) {
	tokyo := time.FixedZone("JST", 9*60*60)
	store := prefs.NewMemStore()
	store.Put(prefs.Preferences{UserID: "u1", QuietStart: 22 * 60, QuietEnd: 7 * 60, Location: tokyo, DeviceTokens: []string{"d1"}})
	now := time.Date(2026, 4, 1, 23, 0, 0, 0, tokyo)
	rec := &recorder{}
	s := &Service{Prefs: store, Transport: rec, Deferred: &DeferredQueue{}, Retry: &RetryQueue{},
		Metrics: metrics.New(), Now: func() time.Time { return now }}

	s.Send(context.Background(), "u1", push.Message{Title: "t"})
	if len(rec.sent) != 0 || s.Deferred.Len() != 1 {
		t.Fatalf("sent=%v deferred=%d", rec.sent, s.Deferred.Len())
	}
	now = time.Date(2026, 4, 2, 7, 0, 0, 0, tokyo)
	s.FlushDeferred(context.Background())
	if len(rec.sent) != 1 {
		t.Fatalf("after quiet hours: sent=%v", rec.sent)
	}
}
