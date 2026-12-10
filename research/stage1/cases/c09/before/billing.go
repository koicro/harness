package billing

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// LineItem は注文の 1 行で、単価と数量を持つ。
type LineItem struct {
	UnitPrice Yen
	Quantity  ItemCount
}

// Amount は行の金額(単価 × 数量)を返す。
func (l LineItem) Amount() Yen { return l.UnitPrice * Yen(l.Quantity) }

// Order は注文である。
type Order struct{ Lines []LineItem }

// Subtotal は注文の小計(行の金額の合計)を返す。
func (o Order) Subtotal() Yen {
	var total Yen
	for _, l := range o.Lines {
		total += l.Amount()
	}
	return total
}

// Invoice は注文に対する請求書である。
type Invoice struct{ Order Order }

// billable は請求規則 B1 で請求の対象になる金額を返す。B1 は小計の定義とは別に改定される(現在は小計と同じ)。
func (i Invoice) billable() Yen { return i.Order.Subtotal() }

// Amount は請求額を返す。
func (i Invoice) Amount() Yen { return i.billable() }
