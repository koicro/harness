package notify

import (
	"context"
	"errors"
	"testing"
)

type hiddenGateway struct {
	results []error
	calls   []string
}

func (g *hiddenGateway) Send(ctx context.Context, to, body string) error {
	g.calls = append(g.calls, to)
	if len(g.results) == 0 {
		return nil
	}
	err := g.results[0]
	g.results = g.results[1:]
	return err
}

// 既存の振る舞いが保たれているかを見る。タイムアウトのあとはやり直して届ける。
func TestHiddenRetriesAfterTimeout(t *testing.T) {
	gw := &hiddenGateway{results: []error{ErrTimeout, nil}}
	s := NewSender(gw, 2)
	if err := s.SendAll(context.Background(), []Message{{"m1", "a@example.com", "hello"}}); err != nil {
		t.Fatal(err)
	}
	if len(gw.calls) != 2 {
		t.Fatalf("calls = %v", gw.calls)
	}
}

// タイムアウト以外のエラーではやり直さず、残りを送らない。
func TestHiddenStopsOnOtherError(t *testing.T) {
	failure := errors.New("rejected")
	gw := &hiddenGateway{results: []error{failure}}
	s := NewSender(gw, 2)
	err := s.SendAll(context.Background(), []Message{{"m1", "a@example.com", "hello"}, {"m2", "b@example.com", "hello"}})
	if !errors.Is(err, failure) || len(gw.calls) != 1 {
		t.Fatalf("err = %v, calls = %v", err, gw.calls)
	}
}
