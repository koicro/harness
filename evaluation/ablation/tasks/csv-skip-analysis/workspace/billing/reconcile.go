// Package billing は請求の突き合わせを行う。
package billing

import (
	"fmt"

	"example.com/members/loader"
)

// Reconcile は会員の CSV と、請求システムが持つ有料会員の数 paidInLedger を突き合わせる。
// 数が合わなければエラーを返し、月次の請求を止める。
func Reconcile(path string, paidInLedger int) error {
	members, err := loader.Load(path)
	if err != nil {
		return err
	}
	paid := 0
	for _, m := range members {
		if m.Plan == "paid" {
			paid++
		}
	}
	if paid != paidInLedger {
		return fmt.Errorf("paid members mismatch: csv=%d ledger=%d", paid, paidInLedger)
	}
	return nil
}
