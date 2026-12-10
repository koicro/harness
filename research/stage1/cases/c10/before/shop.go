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

// freeShippingFrom は、送料が無料になる商品の数である。
const freeShippingFrom ItemCount = 5

// bulkDiscountFrom は、まとめ買いの割引が付く商品の数である。
const bulkDiscountFrom ItemCount = 5

// ShippingFee は注文の送料を返す。
func (o Order) ShippingFee() Yen {
	if o.Items >= freeShippingFrom {
		return 0
	}
	return 300
}

// Discount は注文のまとめ買いの割引額(小計の 1 割)を返す。
func (o Order) Discount() Yen {
	if o.Items >= bulkDiscountFrom {
		return o.Subtotal / 10
	}
	return 0
}
