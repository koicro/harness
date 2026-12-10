package shop

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// ShippingRule は送料の規則である。FreeFrom 個以上で送料が無料になり、それ未満は Fee がかかる。
type ShippingRule struct {
	FreeFrom ItemCount
	Fee      Yen
}

// FeeFor は商品の数 n の送料を返す。
func (r ShippingRule) FeeFor(n ItemCount) Yen {
	if n >= r.FreeFrom {
		return 0
	}
	return r.Fee
}

var defaultShipping = ShippingRule{FreeFrom: 5, Fee: 300}

// Cart は購入前のカートである。
type Cart struct{ Items ItemCount }

func (c Cart) ShippingFee() Yen { return defaultShipping.FeeFor(c.Items) }

// Quote は購入前の見積もりである。
type Quote struct{ Items ItemCount }

func (q Quote) ShippingFee() Yen { return defaultShipping.FeeFor(q.Items) }
