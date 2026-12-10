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

// OrderHeader は注文の見出しで、届け先を持つ。
type OrderHeader struct{ shipTo string }

// OrderBody は注文の本体で、明細を持つ。
type OrderBody struct{ lines []LineItem }

// OrderTotals は注文の合計を求める。
type OrderTotals struct{ body OrderBody }

// Sum は本体の明細の合計を返す。
func (t OrderTotals) Sum() Yen {
	var s Yen
	for _, l := range t.body.lines {
		s += l.Amount()
	}
	return s
}

// Order は注文で、見出しと本体を持つ。ユースケースは、注文の合計を求めることだけである。
type Order struct {
	header OrderHeader
	body   OrderBody
}

// NewOrder は届け先 shipTo と明細 lines の注文を返す。
func NewOrder(shipTo string, lines []LineItem) Order {
	return Order{header: OrderHeader{shipTo: shipTo}, body: OrderBody{lines: lines}}
}

// Total は注文の合計を返す。
func (o Order) Total() Yen { return OrderTotals{body: o.body}.Sum() }
