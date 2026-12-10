package shop

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// Order は注文で、商品の数と小計を持つ。
type Order struct {
	Items    ItemCount
	Subtotal Yen
}

// minItems は、送料の無料とまとめ買いの割引が適用される商品の数である。
const minItems ItemCount = 5

// ShippingFee は注文の送料を返す。
func (o Order) ShippingFee() Yen {
	if o.Items >= minItems {
		return 0
	}
	return 300
}

// Discount は注文のまとめ買いの割引額(小計の 1 割)を返す。
func (o Order) Discount() Yen {
	if o.Items >= minItems {
		return o.Subtotal / 10
	}
	return 0
}
