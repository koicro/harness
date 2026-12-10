package shop

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// FeeRule は料金の規則である。FreeFrom 個以上で料金が無料になり、それ未満は Fee がかかる。
type FeeRule struct {
	FreeFrom ItemCount
	Fee      Yen
}

// FeeFor は商品の数 n の料金を返す。
func (r FeeRule) FeeFor(n ItemCount) Yen {
	if n >= r.FreeFrom {
		return 0
	}
	return r.Fee
}

var defaultFee = FeeRule{FreeFrom: 5, Fee: 300}

// Cart は購入前のカートである。
type Cart struct{ Items ItemCount }

func (c Cart) Fee() Yen { return defaultFee.FeeFor(c.Items) }

// Quote は購入前の見積もりである。
type Quote struct{ Items ItemCount }

func (q Quote) Fee() Yen { return defaultFee.FeeFor(q.Items) }
