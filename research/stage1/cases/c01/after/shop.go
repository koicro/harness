package shop

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// ShippingRule は送料規則である。FreeFrom 個以上で送料が無料になり、それ未満は Fee がかかる。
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

// S1 は送料規則 S1 である。カートと見積もりが従う。
var S1 = ShippingRule{FreeFrom: 5, Fee: 300}

// Cart は購入前のカートである。
type Cart struct{ Items ItemCount }

// ShippingFee はカートの送料を返す。送料規則 S1 に従う。
func (c Cart) ShippingFee() Yen { return S1.FeeFor(c.Items) }

// Quote は購入前の見積もりである。
type Quote struct{ Items ItemCount }

// ShippingFee は見積もりの送料を返す。送料規則 S1 に従う。
func (q Quote) ShippingFee() Yen { return S1.FeeFor(q.Items) }
