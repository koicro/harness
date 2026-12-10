package shop

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// Cart は購入前のカートである。
type Cart struct{ Items ItemCount }

// ShippingFee はカートの送料を返す。送料規則 S1 に従う。S1 を改定するときは、見積もりにも同時に適用する。
func (c Cart) ShippingFee() Yen {
	if c.Items >= 5 {
		return 0
	}
	return 300
}

// Quote は購入前の見積もりである。
type Quote struct{ Items ItemCount }

// ShippingFee は見積もりの送料を返す。送料規則 S1 に従う。S1 を改定するときは、カートにも同時に適用する。
func (q Quote) ShippingFee() Yen {
	if q.Items >= 5 {
		return 0
	}
	return 300
}
