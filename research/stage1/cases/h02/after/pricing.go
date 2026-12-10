package pricing

// Yen は日本円の金額である。
type Yen int

// Order は注文で、小計を持つ。
type Order struct{ Subtotal Yen }

// Total は注文の支払額を返す。
func (o Order) Total() Yen { return o.Subtotal }
