package report

import "testing"

func TestSummaryEmpty(t *testing.T) {
	if got := Summary(nil); got != "明細なし" {
		t.Fatalf("Summary(nil) = %q", got)
	}
}
