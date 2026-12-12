package expenses_test

import (
	"errors"
	"testing"

	"example.com/expenses"
)

func TestAddEmployeeNumbersInOrder(t *testing.T) {
	s := expenses.NewService()
	boss, err := s.AddEmployee("代表 花子", 0)
	if err != nil || boss != 1 {
		t.Fatalf("AddEmployee = %v, %v", boss, err)
	}
	member, err := s.AddEmployee("  山田 太郎  ", boss)
	if err != nil || member != 2 {
		t.Fatalf("AddEmployee = %v, %v", member, err)
	}
}

func TestAddEmployeeRejectsInvalidName(t *testing.T) {
	s := expenses.NewService()
	if _, err := s.AddEmployee("   ", 0); !errors.Is(err, expenses.ErrInvalidName) {
		t.Fatalf("空の氏名: %v", err)
	}
	if _, err := s.AddEmployee("あいうえおかきくけこあいうえおかきくけこあいうえおかきくけこあいうえおかきくけこあいうえおかきくけこあ", 0); !errors.Is(err, expenses.ErrInvalidName) {
		t.Fatalf("51 文字の氏名: %v", err)
	}
}

func TestAddEmployeeRejectsUnknownManager(t *testing.T) {
	s := expenses.NewService()
	if _, err := s.AddEmployee("山田 太郎", 7); !errors.Is(err, expenses.ErrUnknownEmployee) {
		t.Fatalf("いない上長: %v", err)
	}
}
