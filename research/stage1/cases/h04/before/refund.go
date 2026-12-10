package refund

// Yen は日本円の金額である。
type Yen int

// Payment は支払いで、支払額を持つ。
type Payment struct{ Paid Yen }

// capAt は amount を limit で頭打ちにした額を返す。
func capAt(amount, limit Yen) Yen {
	if amount > limit {
		return limit
	}
	return amount
}

// Refund は返金の依頼で、依頼額を持つ。
type Refund struct{ Requested Yen }

// Amount は支払い p に対して返金する額を返す。返金は支払額を超えない。
func (r Refund) Amount(p Payment) Yen { return capAt(r.Requested, p.Paid) }
