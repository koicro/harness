// Package notify は会員へのプッシュ通知を送る。
package notify

import (
	"context"
	"errors"
	"time"

	"example.com/notifier/metrics"
	"example.com/notifier/prefs"
	"example.com/notifier/push"
)

// Service はプッシュ通知の送信を受け付ける。
type Service struct {
	Prefs     prefs.Store
	Transport push.Transport
	Deferred  *DeferredQueue
	Retry     *RetryQueue
	Metrics   *metrics.Counters
	// Now は現在時刻。nil なら time.Now。
	Now func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Send は会員の全端末に通知を送る。停止時間帯なら、停止時間帯が終わるまで保留する。
func (s *Service) Send(ctx context.Context, userID string, m push.Message) error {
	p, err := s.Prefs.Get(userID)
	if err != nil {
		return err
	}
	now := s.now()
	if p.InQuietHours(now) {
		s.Deferred.Add(Deferred{UserID: userID, Message: m, NotBefore: p.QuietEndAfter(now)})
		s.Metrics.Inc("push_deferred")
		return nil
	}
	for _, token := range p.DeviceTokens {
		s.deliver(ctx, userID, token, m)
	}
	return nil
}

// deliver は端末1台に送る。一時的な失敗なら再送の待ち行列に入れる。
func (s *Service) deliver(ctx context.Context, userID, token string, m push.Message) {
	err := s.Transport.Send(ctx, token, m)
	switch {
	case err == nil:
		s.Metrics.Inc("push_sent")
	case errors.Is(err, push.ErrTemporary):
		s.Retry.Enqueue(Job{UserID: userID, Token: token, Message: m, Attempt: 1, Due: s.now().Add(Backoff(1))})
		s.Metrics.Inc("push_retry_scheduled")
	default:
		s.Metrics.Inc("push_failed")
	}
}
