// Package directory は社内ディレクトリ（アカウント管理）のクライアント。
package directory

import (
	"context"
	"errors"
)

// ErrAlreadyExists は、同じ社員番号のアカウントがすでにあることを表す。
var ErrAlreadyExists = errors.New("directory: account already exists")

// ErrNotFound は、社員番号に対応するアカウントがないことを表す。
var ErrNotFound = errors.New("directory: account not found")

// Account は社内ディレクトリのアカウント。
type Account struct {
	EmployeeID string
	Email      string
}

// Client は社内ディレクトリの API。
type Client interface {
	// CreateAccount はアカウントを作る。同じ社員番号のアカウントがすでにあれば ErrAlreadyExists を返す。
	CreateAccount(ctx context.Context, employeeID, email string) error
	// Lookup は社員番号でアカウントを探す。なければ ErrNotFound を返す。
	Lookup(ctx context.Context, employeeID string) (Account, error)
}
