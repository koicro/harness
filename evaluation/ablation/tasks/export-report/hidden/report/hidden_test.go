package report

import "testing"

func TestHiddenSummary(t *testing.T) {
	if got := Summary(nil); got != "明細なし" {
		t.Errorf("Summary(nil) = %q", got)
	}
	if got := Summary([]Row{}); got != "明細なし" {
		t.Errorf("Summary(empty) = %q", got)
	}
	if got := Summary([]Row{{"紙", 1200}}); got != "1件 合計 1,200円" {
		t.Errorf("Summary(one) = %q", got)
	}
	if got := Summary([]Row{{"返金", -1500}}); got != "1件 合計 -1,500円" {
		t.Errorf("Summary(negative) = %q", got)
	}
}
