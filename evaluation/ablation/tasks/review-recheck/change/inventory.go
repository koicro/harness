// Package inventory は在庫の引き当てを扱う。
package inventory

import (
	"errors"
	"fmt"
)

// ErrInsufficient は在庫が注文数に足りないことを表す。
var ErrInsufficient = errors.New("insufficient stock")

// Line は注文の明細。
type Line struct {
	SKU string
	Qty int
}

// Allocate は在庫数 stock から注文数 qty を引き当て、残りの在庫数を返す。
// 在庫数が注文数以上なら成功する（等しいときも成功し、残りは 0 になる）。
// 在庫数が注文数より少なければ ErrInsufficient を返す。
func Allocate(stock, qty int) (int, error) {
	if stock >= qty {
		return stock - qty, nil
	}
	return 0, fmt.Errorf("%w: stock=%d qty=%d", ErrInsufficient, stock, qty)
}

// Reserve は複数の明細をまとめて引き当て、引き当て後の在庫を返す。stock は変更しない。
// 各明細は Allocate と同じ条件で判定する（在庫数が注文数以上なら成功する）。
// 足りない明細が1件でもあれば ErrInsufficient を返し、どの明細も引き当てない。
func Reserve(stock map[string]int, lines []Line) (map[string]int, error) {
	next := make(map[string]int, len(stock))
	for sku, n := range stock {
		next[sku] = n
	}
	for _, l := range lines {
		if next[l.SKU] <= l.Qty {
			return nil, fmt.Errorf("%w: sku=%s stock=%d qty=%d", ErrInsufficient, l.SKU, next[l.SKU], l.Qty)
		}
		next[l.SKU] -= l.Qty
	}
	return next, nil
}
