// Package checkout は注文の金額を計算する。
package checkout

// Item は注文の明細1行。
type Item struct {
	Name  string
	Price int // 税込の単価（円）
	Qty   int
}

// Order は1件の注文。
type Order struct {
	Items      []Item
	Points     int    // 利用するポイント（1ポイント = 1円）
	Prefecture string // 配送先の都道府県
}

// Subtotal は商品の合計（ポイント利用前）を返す。
func Subtotal(o Order) int {
	total := 0
	for _, it := range o.Items {
		total += it.Price * it.Qty
	}
	return total
}

// PointDiscount はポイントによる値引き額を返す。商品の合計を超えては使えない。
func PointDiscount(o Order) int {
	switch sub := Subtotal(o); {
	case o.Points <= 0:
		return 0
	case o.Points > sub:
		return sub
	default:
		return o.Points
	}
}

// ShippingFee は配送先の送料に、送料の規則（shipping.go）を順に適用して返す。
func ShippingFee(o Order) int {
	fee := baseShippingFee(o)
	for _, r := range rules {
		fee = r.Apply(o, fee)
	}
	return fee
}

// baseShippingFee は配送先で決まる送料を返す。
func baseShippingFee(o Order) int {
	switch o.Prefecture {
	case "北海道", "沖縄県":
		return 1200
	default:
		return 800
	}
}

// Total は支払う金額を返す。
func Total(o Order) int {
	return Subtotal(o) - PointDiscount(o) + ShippingFee(o)
}
