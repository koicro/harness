package inventory

import (
	"errors"
	"testing"
)

func TestAllocateWithSpareStock(t *testing.T) {
	rest, err := Allocate(10, 3)
	if err != nil || rest != 7 {
		t.Fatalf("Allocate(10, 3) = %d, %v", rest, err)
	}
}

func TestAllocateShortage(t *testing.T) {
	if _, err := Allocate(2, 3); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("Allocate(2, 3) error = %v", err)
	}
}

func TestReserveWithSpareStock(t *testing.T) {
	next, err := Reserve(map[string]int{"A": 5, "B": 4}, []Line{{"A", 2}, {"B", 1}})
	if err != nil || next["A"] != 3 || next["B"] != 3 {
		t.Fatalf("Reserve = %v, %v", next, err)
	}
}

func TestAllocateExactStock(t *testing.T) {
	rest, err := Allocate(5, 5)
	if err != nil || rest != 0 {
		t.Fatalf("Allocate(5, 5) = %d, %v", rest, err)
	}
}
