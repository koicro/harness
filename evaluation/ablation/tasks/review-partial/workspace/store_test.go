package inventory

import (
	"errors"
	"testing"
)

func TestReserve(t *testing.T) {
	s := NewStore(map[string]int{"A": 3})
	if err := s.Reserve(Line{"A", 3}); err != nil || s.Stock("A") != 0 {
		t.Fatalf("Reserve: stock=%d err=%v", s.Stock("A"), err)
	}
	if err := s.Reserve(Line{"A", 1}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("Reserve on empty stock: %v", err)
	}
}
