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

// Cart は購入前のカートである。行は Add でだけ増え、上限を超えない。
type Cart struct{ lines []LineItem }

// Len はカートの行の数を返す。
func (c *Cart) Len() int { return len(c.lines) }

// Add は行 l を足す。上限に達していれば ErrFull を返す。
func (c *Cart) Add(l LineItem) error {
	if len(c.lines) >= MaxLines {
		return ErrFull
	}
	c.lines = append(c.lines, l)
	return nil
}

// AddToCart はカート c に行 l を足す。上限に達していれば ErrFull を返す。
func AddToCart(c *Cart, l LineItem) error { return c.Add(l) }
