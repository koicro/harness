// Package vendor は PC の発注先のクライアント。
package vendor

import "context"

// Order は PC の発注。
type Order struct {
	// ClientOrderID は発注元が付ける番号。同じ値の発注は30日間は重複とみなされ、
	// 新しい発注を作らずに既存の発注番号が返る。
	ClientOrderID string
	EmployeeID    string
	Model         string
}

// Client は発注先の API。発注すると費用が発生する。
type Client interface {
	// OrderLaptop は PC を発注し、発注先の発注番号を返す。
	OrderLaptop(ctx context.Context, order Order) (string, error)
}
