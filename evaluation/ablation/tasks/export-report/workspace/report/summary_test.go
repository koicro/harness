package report

import "testing"

func TestSummary(t *testing.T) {
	got := Summary([]Row{{"紙", 1200}, {"インク", 3400}})
	if got != "2件 合計 4,600円" {
		t.Fatalf("Summary = %q", got)
	}
}
