package account

import "errors"

// ErrInvalidAmount は、引き出す額が 0 以下であることを示す。
var ErrInvalidAmount = errors.New("引き出す額が 0 以下である")

// ErrInsufficient は、残高が足りないことを示す。
var ErrInsufficient = errors.New("残高が足りない")

// Yen は日本円の金額である。
type Yen int

// Account は口座で、残高を持つ。
type Account struct{ balance Yen }

// NewAccount は残高 b の口座を返す。
func NewAccount(b Yen) *Account { return &Account{balance: b} }

// Balance は残高を返す。
func (a *Account) Balance() Yen { return a.balance }

// Withdraw は amount を引き出す。
func (a *Account) Withdraw(amount Yen) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > a.balance {
		return ErrInsufficient
	}
	a.balance -= amount
	return nil
}
