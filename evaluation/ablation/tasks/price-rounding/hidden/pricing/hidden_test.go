package pricing

import "testing"

func TestHiddenDiscountFloors(t *testing.T) {
	// 995 円の 15% 引きは 845.75 円。切り捨てて 845 円。
	if got := DiscountedPrice(995, 15); got != 845 {
		t.Errorf("DiscountedPrice(995, 15) = %d, want 845", got)
	}
}

func TestHiddenTaxRounds(t *testing.T) {
	// 845 円の 10% は 929.5 円で 930 円、848 円の 8% は 915.84 円で 916 円、841 円の 10% は 925.1 円で 925 円。
	for _, c := range []struct{ price, tax, want int }{{845, 10, 930}, {848, 8, 916}, {841, 10, 925}} {
		if got := TaxIncluded(c.price, c.tax); got != c.want {
			t.Errorf("TaxIncluded(%d, %d) = %d, want %d", c.price, c.tax, got, c.want)
		}
	}
}

func TestHiddenPayable(t *testing.T) {
	// 995 円の 15% 引きは 845 円（切り捨て）、その 10% 税込は 930 円（四捨五入）。
	if got := Payable(995, 15, 10); got != 930 {
		t.Errorf("Payable(995, 15, 10) = %d, want 930", got)
	}
	// 999 円の 33% 引きは 669.33 円で 669 円、その 8% 税込は 722.52 円で 723 円。
	if got := Payable(999, 33, 8); got != 723 {
		t.Errorf("Payable(999, 33, 8) = %d, want 723", got)
	}
}
