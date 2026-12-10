package shop

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// feeBelow は、n が threshold 以上なら 0、未満なら fee を返す。
func feeBelow(n, threshold ItemCount, fee Yen) Yen {
	if n >= threshold {
		return 0
	}
	return fee
}

// ShippingRule は送料規則 S1 である。FreeFrom 個以上で送料が無料になる。
type ShippingRule struct {
	FreeFrom ItemCount
	Fee      Yen
}

// FeeFor は商品の数 n の送料を返す。
func (r ShippingRule) FeeFor(n ItemCount) Yen { return feeBelow(n, r.FreeFrom, r.Fee) }

// ServiceFeeRule はサービス料規則 S2 である。S2 は S1 とは別に改定される。
type ServiceFeeRule struct {
	WaivedFrom ItemCount
	Fee        Yen
}

// FeeFor は商品の数 n のサービス料を返す。
func (r ServiceFeeRule) FeeFor(n ItemCount) Yen { return feeBelow(n, r.WaivedFrom, r.Fee) }

// Order は注文である。
type Order struct{ Items ItemCount }

// Charges は注文の送料とサービス料を返す。
func (o Order) Charges(s ShippingRule, f ServiceFeeRule) (shipping, service Yen) {
	return s.FeeFor(o.Items), f.FeeFor(o.Items)
}
