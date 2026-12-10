package cart

// ItemCount は商品の数である。
type ItemCount int

// Yen は日本円の金額である。
type Yen int

// LineItem はカートの 1 行で、単価と数量を持つ。
type LineItem struct {
	UnitPrice Yen
	Quantity  ItemCount
}

// Amount は行の金額(単価 × 数量)を返す。
func (l LineItem) Amount() Yen { return l.UnitPrice * Yen(l.Quantity) }

// Cart は購入前のカートである。
type Cart struct{ Lines []LineItem }

func (c Cart) sumLines() Yen {
	var total Yen
	for _, l := range c.Lines {
		total += l.Amount()
	}
	return total
}

// Subtotal はカートの小計(行の金額の合計)を返す。
func (c Cart) Subtotal() Yen { return c.sumLines() }
