package pricing

// Yen は日本円の金額である。
type Yen int

// Order は注文で、小計を持つ。
type Order struct{ Subtotal Yen }

// DiscountPolicy は割引の方針である。会員割引やクーポンを足すときのために置く。
type DiscountPolicy interface {
	Discount(o Order) Yen
}

// noDiscount は割引をしない方針である。今ある方針はこれだけである。
type noDiscount struct{}

func (noDiscount) Discount(Order) Yen { return 0 }

var policy DiscountPolicy = noDiscount{}

// Total は注文の支払額を返す。
func (o Order) Total() Yen { return o.Subtotal - policy.Discount(o) }
