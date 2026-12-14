package pricing

import "testing"

func TestDiscountedPrice(t *testing.T) {
	if got := DiscountedPrice(1000, 20); got != 800 {
		t.Fatalf("DiscountedPrice(1000, 20) = %d", got)
	}
}

func TestTaxIncluded(t *testing.T) {
	if got := TaxIncluded(1000, 10); got != 1100 {
		t.Fatalf("TaxIncluded(1000, 10) = %d", got)
	}
}
