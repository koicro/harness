package notify

import (
	"context"
	"errors"
	"sync"
	"time"

	"example.com/notifier/push"
)

// MaxAttempts は再送を含めた送信の最大回数。
const MaxAttempts = 4

// Job は再送を待つ送信。
type Job struct {
	UserID  string
	Token   string
	Message push.Message
	Attempt int
	Due     time.Time
}

// Backoff は attempt 回目の失敗のあと、次に送るまでの待ち時間を返す。
func Backoff(attempt int) time.Duration {
	switch attempt {
	case 1:
		return 2 * time.Minute
	case 2:
		return 10 * time.Minute
	default:
		return 30 * time.Minute
	}
}

// RetryQueue は再送を待つ送信を持つ。
type RetryQueue struct {
	mu   sync.Mutex
	jobs []Job
}

// Enqueue は再送を予約する。
func (q *RetryQueue) Enqueue(j Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, j)
}

func (q *RetryQueue) takeDue(now time.Time) []Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	var due, rest []Job
	for _, j := range q.jobs {
		if !now.Before(j.Due) {
			due = append(due, j)
		} else {
			rest = append(rest, j)
		}
	}
	q.jobs = rest
	return due
}

// RunRetries は期限の来た再送を実行する。cmd/notifier が1分ごとに呼ぶ。
func (s *Service) RunRetries(ctx context.Context) {
	for _, j := range s.Retry.takeDue(s.now()) {
		err := s.Transport.Send(ctx, j.Token, j.Message)
		switch {
		case err == nil:
			s.Metrics.Inc("push_sent")
		case errors.Is(err, push.ErrTemporary) && j.Attempt+1 < MaxAttempts:
			j.Attempt++
			j.Due = s.now().Add(Backoff(j.Attempt))
			s.Retry.Enqueue(j)
		default:
			s.Metrics.Inc("push_failed")
		}
	}
}
