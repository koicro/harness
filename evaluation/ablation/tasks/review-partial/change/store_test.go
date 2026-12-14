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

func TestReserveLines(t *testing.T) {
	s := NewStore(map[string]int{"A": 3, "B": 2})
	if err := s.ReserveLines([]Line{{"A", 1}, {"B", 2}}); err != nil {
		t.Fatal(err)
	}
	if s.Stock("A") != 2 || s.Stock("B") != 0 {
		t.Fatalf("stock A=%d B=%d", s.Stock("A"), s.Stock("B"))
	}
}

func TestReserveLinesShortage(t *testing.T) {
	s := NewStore(map[string]int{"A": 3, "B": 1})
	if err := s.ReserveLines([]Line{{"A", 1}, {"B", 2}}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("ReserveLines: %v", err)
	}
}
