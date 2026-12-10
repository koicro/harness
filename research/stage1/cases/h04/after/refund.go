package refund

// Yen は日本円の金額である。
type Yen int

// Payment は支払いで、支払額を持つ。
type Payment struct{ Paid Yen }

// Refundable は支払い p から返金できる上限の額を返す。返金は支払額を超えない。
func (p Payment) Refundable(requested Yen) Yen {
	if requested > p.Paid {
		return p.Paid
	}
	return requested
}

// Refund は返金の依頼で、依頼額を持つ。
type Refund struct{ Requested Yen }

// Amount は支払い p に対して返金する額を返す。
func (r Refund) Amount(p Payment) Yen { return p.Refundable(r.Requested) }
