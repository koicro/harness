package cart

import "errors"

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

// MaxLines はカートに入れられる行の上限である。
const MaxLines = 3

// ErrFull はカートが上限に達していることを示す。
var ErrFull = errors.New("カートが上限に達している")

// Cart は購入前のカートである。
type Cart struct{ Lines []LineItem }

// Len はカートの行の数を返す。
func (c *Cart) Len() int { return len(c.Lines) }

// AddToCart はカート c に行 l を足す。上限に達していれば ErrFull を返す。
func AddToCart(c *Cart, l LineItem) error {
	if len(c.Lines) >= MaxLines {
		return ErrFull
	}
	c.Lines = append(c.Lines, l)
	return nil
}
