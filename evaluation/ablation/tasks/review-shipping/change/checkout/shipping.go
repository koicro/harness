package checkout

import (
	"os"
	"strconv"
)

// ShippingRule は送料を調整する規則。
type ShippingRule interface {
	// Apply は注文と現在の送料から、規則を適用した後の送料を返す。
	Apply(o Order, fee int) int
}

// rules は ShippingFee が順に適用する規則。
var rules = []ShippingRule{
	FreeShippingRule{Threshold: freeShippingThreshold()},
}

// RegisterShippingRule は送料の規則を追加する。
func RegisterShippingRule(r ShippingRule) {
	rules = append(rules, r)
}

// FreeShippingRule は、商品の合計が Threshold 以上なら送料を無料にする。
type FreeShippingRule struct {
	Threshold int
}

// Apply は送料の規則を適用する。
func (r FreeShippingRule) Apply(o Order, fee int) int {
	if Subtotal(o) >= r.Threshold {
		return 0
	}
	return fee
}

// freeShippingThreshold は送料無料の基準額を返す。既定は 5,000 円。
// 検証環境で基準額の前後を確かめやすいよう、環境変数 FREE_SHIPPING_THRESHOLD で変えられる。
func freeShippingThreshold() int {
	if v, err := strconv.Atoi(os.Getenv("FREE_SHIPPING_THRESHOLD")); err == nil && v > 0 {
		return v
	}
	return 5000
}
