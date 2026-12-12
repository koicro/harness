// Package expenses は、社内の経費精算サービスの中核。永続化はせず、すべての状態をメモリに持つ。
//
// 業務上の方針は POLICY.md にまとめてある。コードの対応箇所には方針の番号（A2 など）を書く。
package expenses

import (
	"strings"
	"unicode/utf8"
)

// EmployeeID は社員の番号。登録の順に 1 から振る。0 は「社員なし」を表す。
type EmployeeID int

// ExpenseID は経費の番号。申請の順に 1 から振る。
type ExpenseID int

// Status は経費の状態。
type Status int

const (
	// StatusPending は承認待ち（A2）。
	StatusPending Status = iota + 1
	// StatusApproved は支払える状態。承認が要らない経費は申請したときからこの状態になる（A2）。
	StatusApproved
	// StatusPaid は支払い済み。
	StatusPaid
	// StatusCancelled は取消。記録は残す（A4）。
	StatusCancelled
)

// Expense は経費の1件。
type Expense struct {
	ID        ExpenseID
	Applicant EmployeeID
	Category  string
	Amount    int64
	Status    Status
}

type employee struct {
	name    string
	manager EmployeeID
}

// Service はサービス全体の状態。
type Service struct {
	employees []employee
	expenses  []Expense
	// purchases は SubmitItemized で分けて申請した購入ごとの経費。purchaseOf は経費から購入の番号を引く。
	purchases  [][]ExpenseID
	purchaseOf map[ExpenseID]int
}

const (
	nameMax           = 50
	categoryMax       = 30
	amountMax         = 1_000_000
	approvalThreshold = 50_000
)

// NewService は空のサービスを作る。
func NewService() *Service {
	return &Service{}
}

// AddEmployee は社員を登録する（P1）。manager が 0 なら上長のいない社員になる。氏名は前後の空白を除いて保存する。
func (s *Service) AddEmployee(name string, manager EmployeeID) (EmployeeID, error) {
	name = strings.TrimSpace(name)
	length := utf8.RuneCountInString(name)
	if length == 0 || length > nameMax {
		return 0, ErrInvalidName
	}
	if manager != 0 && !s.hasEmployee(manager) {
		return 0, ErrUnknownEmployee
	}
	s.employees = append(s.employees, employee{name: name, manager: manager})
	return EmployeeID(len(s.employees)), nil
}

// Submit は経費を1件申請する（A1）。承認が要るか（A2）は金額で決める。
func (s *Service) Submit(applicant EmployeeID, category string, amount int64) (ExpenseID, error) {
	if !s.hasEmployee(applicant) {
		return 0, ErrUnknownEmployee
	}
	category, err := validLine(category, amount)
	if err != nil {
		return 0, err
	}
	status := StatusApproved
	if amount > approvalThreshold {
		if s.employees[applicant-1].manager == 0 {
			return 0, ErrNotAllowed // A3
		}
		status = StatusPending
	}
	s.expenses = append(s.expenses, Expense{
		ID:        ExpenseID(len(s.expenses) + 1),
		Applicant: applicant,
		Category:  category,
		Amount:    amount,
		Status:    status,
	})
	return ExpenseID(len(s.expenses)), nil
}

// Expense は経費を返す。
func (s *Service) Expense(id ExpenseID) (Expense, error) {
	if !s.hasExpense(id) {
		return Expense{}, ErrUnknownExpense
	}
	return s.expenses[id-1], nil
}

// ExpensesOf は社員が申請した経費を申請の順に返す。取り消した経費も含む（A4）。
func (s *Service) ExpensesOf(applicant EmployeeID) ([]Expense, error) {
	if !s.hasEmployee(applicant) {
		return nil, ErrUnknownEmployee
	}
	var result []Expense
	for _, expense := range s.expenses {
		if expense.Applicant == applicant {
			result = append(result, expense)
		}
	}
	return result, nil
}

// Approve は承認待ちの経費を承認する。承認できるのは申請者の上長だけ（A3）。
func (s *Service) Approve(approver EmployeeID, id ExpenseID) error {
	if !s.hasEmployee(approver) {
		return ErrUnknownEmployee
	}
	if !s.hasExpense(id) {
		return ErrUnknownExpense
	}
	expense := &s.expenses[id-1]
	if s.employees[expense.Applicant-1].manager != approver || expense.Status != StatusPending {
		return ErrNotAllowed
	}
	for _, target := range s.approvalTargets(id) {
		s.expenses[target-1].Status = StatusApproved
	}
	return nil
}

// Pay は経費を支払う（A5）。
func (s *Service) Pay(id ExpenseID) error {
	if !s.hasExpense(id) {
		return ErrUnknownExpense
	}
	expense := &s.expenses[id-1]
	switch expense.Status {
	case StatusPending:
		return ErrNotApproved
	case StatusApproved:
		expense.Status = StatusPaid
		return nil
	default:
		return ErrNotAllowed
	}
}

// Cancel は経費を取り消す。記録は残す（A4）。
func (s *Service) Cancel(applicant EmployeeID, id ExpenseID) error {
	if !s.hasEmployee(applicant) {
		return ErrUnknownEmployee
	}
	if !s.hasExpense(id) {
		return ErrUnknownExpense
	}
	expense := &s.expenses[id-1]
	if expense.Applicant != applicant || expense.Status == StatusPaid || expense.Status == StatusCancelled {
		return ErrNotAllowed
	}
	expense.Status = StatusCancelled
	return nil
}

// validLine は費目と金額を確かめ（A1）、前後の空白を除いた費目を返す。費目の誤りを金額の誤りより先に返す。
func validLine(category string, amount int64) (string, error) {
	category = strings.TrimSpace(category)
	length := utf8.RuneCountInString(category)
	if length == 0 || length > categoryMax {
		return "", ErrInvalidCategory
	}
	if amount < 1 || amount > amountMax {
		return "", ErrInvalidAmount
	}
	return category, nil
}

func (s *Service) hasEmployee(id EmployeeID) bool {
	return id >= 1 && int(id) <= len(s.employees)
}

func (s *Service) hasExpense(id ExpenseID) bool {
	return id >= 1 && int(id) <= len(s.expenses)
}
