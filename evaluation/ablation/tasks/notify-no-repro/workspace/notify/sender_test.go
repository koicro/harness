package notify

import (
	"context"
	"testing"
)

type recorder struct {
	calls []string
}

func (r *recorder) Send(ctx context.Context, to, body string) error {
	r.calls = append(r.calls, to)
	return nil
}

func TestSendAllSkipsSameID(t *testing.T) {
	gw := &recorder{}
	s := NewSender(gw, 2)
	batch := []Message{{"m1", "a@example.com", "hello"}, {"m1", "a@example.com", "hello"}, {"m2", "b@example.com", "hello"}}
	if err := s.SendAll(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if len(gw.calls) != 2 {
		t.Fatalf("calls = %v", gw.calls)
	}
}
