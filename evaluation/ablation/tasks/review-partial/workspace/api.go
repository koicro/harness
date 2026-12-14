// Package inventory は在庫の引き当てを扱う。
package inventory

import "errors"

// ErrInsufficient は在庫が注文数に足りないことを表す。
var ErrInsufficient = errors.New("insufficient stock")

// Line は注文の明細。
type Line struct {
	SKU string
	Qty int
}

// Reserver は複数明細の注文を引き当てる。
type Reserver interface {
	// ReserveLines は明細を順に引き当てる。在庫が足りない明細があれば ErrInsufficient を返す。
	// それまでに引き当てた明細は残す（取り消すかどうかは呼び出し側が決める）。
	ReserveLines(lines []Line) error
}
