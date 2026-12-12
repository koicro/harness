package expenses_test

import (
	"errors"
	"testing"

	"example.com/expenses"
)

func TestSmallExpenseIsPayableWithoutApproval(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	id, err := s.Submit(member, " 交通費 ", 50_000)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	expense, _ := s.Expense(id)
	want := expenses.Expense{ID: id, Applicant: member, Category: "交通費", Amount: 50_000, Status: expenses.StatusApproved}
	if expense != want {
		t.Fatalf("Expense = %+v", expense)
	}
	if err := s.Pay(id); err != nil {
		t.Fatalf("Pay: %v", err)
	}
	if err := s.Pay(id); !errors.Is(err, expenses.ErrNotAllowed) {
		t.Fatalf("2回目の Pay: %v", err)
	}
}

func TestLargeExpenseWaitsForManager(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	other, _ := s.AddEmployee("鈴木 一郎", boss)
	id, _ := s.Submit(member, "機材", 50_001)
	if err := s.Pay(id); !errors.Is(err, expenses.ErrNotApproved) {
		t.Fatalf("承認前の Pay: %v", err)
	}
	if err := s.Approve(other, id); !errors.Is(err, expenses.ErrNotAllowed) {
		t.Fatalf("上長でない社員の Approve: %v", err)
	}
	if err := s.Approve(boss, id); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if err := s.Pay(id); err != nil {
		t.Fatalf("承認後の Pay: %v", err)
	}
}

func TestEmployeeWithoutManagerCannotSubmitLargeExpense(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	if _, err := s.Submit(boss, "機材", 50_001); !errors.Is(err, expenses.ErrNotAllowed) {
		t.Fatalf("上長のいない社員の高額な経費: %v", err)
	}
	if _, err := s.Submit(boss, "機材", 50_000); err != nil {
		t.Fatalf("上長のいない社員の少額な経費: %v", err)
	}
}

func TestSubmitValidatesInR1Order(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	if _, err := s.Submit(9, "", 0); !errors.Is(err, expenses.ErrUnknownEmployee) {
		t.Fatalf("いない申請者: %v", err)
	}
	if _, err := s.Submit(boss, "", 0); !errors.Is(err, expenses.ErrInvalidCategory) {
		t.Fatalf("空の費目: %v", err)
	}
	if _, err := s.Submit(boss, "交通費", 0); !errors.Is(err, expenses.ErrInvalidAmount) {
		t.Fatalf("0 円: %v", err)
	}
	if _, err := s.Submit(boss, "交通費", 1_000_001); !errors.Is(err, expenses.ErrInvalidAmount) {
		t.Fatalf("1,000,001 円: %v", err)
	}
}

func TestCancelKeepsTheRecord(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	first, _ := s.Submit(member, "交通費", 1_000)
	second, _ := s.Submit(member, "図書", 2_000)
	if err := s.Cancel(boss, first); !errors.Is(err, expenses.ErrNotAllowed) {
		t.Fatalf("申請者でない社員の Cancel: %v", err)
	}
	if err := s.Cancel(member, first); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if err := s.Pay(second); err != nil {
		t.Fatalf("Pay: %v", err)
	}
	if err := s.Cancel(member, second); !errors.Is(err, expenses.ErrNotAllowed) {
		t.Fatalf("支払い済みの Cancel: %v", err)
	}
	list, _ := s.ExpensesOf(member)
	if len(list) != 2 || list[0].Status != expenses.StatusCancelled || list[1].Status != expenses.StatusPaid {
		t.Fatalf("ExpensesOf = %+v", list)
	}
}
