package account

import "errors"

// ErrInvalidAmount は、引き出す額が 0 以下であることを示す。
var ErrInvalidAmount = errors.New("引き出す額が 0 以下である")

// ErrInsufficient は、残高が足りないことを示す。
var ErrInsufficient = errors.New("残高が足りない")

// Account は口座で、円の残高を持つ。
type Account struct{ balance int }

// NewAccount は残高 b 円の口座を返す。
func NewAccount(b int) *Account { return &Account{balance: b} }

// Balance は残高(円)を返す。
func (a *Account) Balance() int { return a.balance }

// Withdraw は amount 円を引き出す。
func (a *Account) Withdraw(amount int) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > a.balance {
		return ErrInsufficient
	}
	a.balance -= amount
	return nil
}
