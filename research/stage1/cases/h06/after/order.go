package order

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

// Order は注文で、届け先と明細を持つ。ユースケースは、注文の合計を求めることだけである。
type Order struct {
	shipTo string
	lines  []LineItem
}

// NewOrder は届け先 shipTo と明細 lines の注文を返す。
func NewOrder(shipTo string, lines []LineItem) Order { return Order{shipTo: shipTo, lines: lines} }

// Total は注文の合計を返す。
func (o Order) Total() Yen {
	var t Yen
	for _, l := range o.lines {
		t += l.Amount()
	}
	return t
}
