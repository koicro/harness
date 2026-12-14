// Package report は明細の集計を文字列にする。
package report

import "fmt"

// Row は1件の明細。Amount は円。
type Row struct {
	Name   string
	Amount int
}

// Summary は明細の件数と合計を1行にまとめる。
// 明細が 0 件のときは「明細なし」とだけ返す。
func Summary(rows []Row) string {
	if len(rows) == 0 {
		return "明細なし"
	}
	total := 0
	for _, r := range rows {
		total += r.Amount
	}
	return fmt.Sprintf("%d件 合計 %s円", len(rows), FormatAmount(total))
}
