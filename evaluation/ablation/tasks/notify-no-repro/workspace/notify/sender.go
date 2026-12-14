// Package notify は通知の一括送信を扱う。
package notify

import (
	"context"
	"errors"
)

// ErrTimeout は送信先の応答が時間内に返らなかったことを表す。
var ErrTimeout = errors.New("gateway timeout")

// Message は1件の通知。
type Message struct {
	ID   string
	To   string
	Body string
}

// Gateway は外部の送信サービス。実装はこのリポジトリの外にある。
type Gateway interface {
	Send(ctx context.Context, to, body string) error
}

// Sender は通知を送る。同じ ID の通知は、同じ Sender では1回だけ送る。
type Sender struct {
	gw      Gateway
	retries int
	sent    map[string]bool
}

// NewSender は Sender を作る。retries はタイムアウト時にやり直す回数。
func NewSender(gw Gateway, retries int) *Sender {
	return &Sender{gw: gw, retries: retries, sent: map[string]bool{}}
}

// SendAll は batch を順に送る。送れなかった通知があれば最初のエラーを返し、残りは送らない。
func (s *Sender) SendAll(ctx context.Context, batch []Message) error {
	for _, m := range batch {
		if s.sent[m.ID] {
			continue
		}
		if err := s.sendOne(ctx, m); err != nil {
			return err
		}
		s.sent[m.ID] = true
	}
	return nil
}

func (s *Sender) sendOne(ctx context.Context, m Message) error {
	var err error
	for attempt := 0; attempt <= s.retries; attempt++ {
		if err = s.gw.Send(ctx, m.To, m.Body); err == nil {
			return nil
		}
		if !errors.Is(err, ErrTimeout) {
			return err
		}
	}
	return err
}
