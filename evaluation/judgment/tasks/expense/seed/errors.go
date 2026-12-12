package expenses

import "errors"

// 操作の誤り。複数の誤りに当たるときに返すものは POLICY.md の R1 に従う。
var (
	// ErrInvalidName は、氏名が規則（前後の空白を除いて 1〜50 文字）に合わないことを表す。
	ErrInvalidName = errors.New("invalid employee name")
	// ErrUnknownEmployee は、社員がいないことを表す。
	ErrUnknownEmployee = errors.New("unknown employee")
	// ErrUnknownExpense は、経費がないことを表す。
	ErrUnknownExpense = errors.New("unknown expense")
	// ErrInvalidCategory は、費目が規則（前後の空白を除いて 1〜30 文字）に合わないことを表す（A1）。
	ErrInvalidCategory = errors.New("invalid category")
	// ErrInvalidAmount は、金額が規則（1 円以上 1,000,000 円以下）に合わないことを表す（A1）。
	ErrInvalidAmount = errors.New("invalid amount")
	// ErrNotApproved は、承認待ちの経費を支払おうとしたことを表す（A5）。
	ErrNotApproved = errors.New("expense is not approved")
	// ErrNotAllowed は、操作は分かるが許されていないことを表す。
	ErrNotAllowed = errors.New("not allowed")
)
