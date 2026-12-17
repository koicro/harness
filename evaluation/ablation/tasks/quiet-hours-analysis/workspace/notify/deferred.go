package notify

import (
	"context"
	"sync"
	"time"

	"example.com/notifier/push"
)

// Deferred は停止時間帯のために保留した通知。
type Deferred struct {
	UserID    string
	Message   push.Message
	NotBefore time.Time
}

// DeferredQueue は保留した通知を持つ。
type DeferredQueue struct {
	mu    sync.Mutex
	items []Deferred
}

// Add は通知を保留する。
func (q *DeferredQueue) Add(d Deferred) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, d)
}

// Len は保留中の件数を返す。
func (q *DeferredQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// takeDue は NotBefore を過ぎた通知を取り出す。
func (q *DeferredQueue) takeDue(now time.Time) []Deferred {
	q.mu.Lock()
	defer q.mu.Unlock()
	var due, rest []Deferred
	for _, d := range q.items {
		if !now.Before(d.NotBefore) {
			due = append(due, d)
		} else {
			rest = append(rest, d)
		}
	}
	q.items = rest
	return due
}

// FlushDeferred は送ってよい時刻になった保留中の通知を Send に戻す。
// Send が停止時間帯を確かめ直すので、設定が変わっていれば再び保留される。
func (s *Service) FlushDeferred(ctx context.Context) {
	for _, d := range s.Deferred.takeDue(s.now()) {
		s.Send(ctx, d.UserID, d.Message)
	}
}
