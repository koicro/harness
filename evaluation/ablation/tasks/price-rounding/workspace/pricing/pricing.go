// Package pricing は価格の計算を扱う。金額は円の整数で表す。
package pricing

import "math"

// DiscountedPrice は price から percentOff パーセントを引いた価格を返す。
// 円未満の端数は切り捨てる（顧客に有利な向きではなく、表示価格の規則による）。
func DiscountedPrice(price, percentOff int) int {
	rate := float64(100-percentOff) / 100
	amount := float64(price) * rate
	return int(math.Floor(amount))
}

// TaxIncluded は price に taxPercent パーセントの税を加えた価格を返す。
// 円未満の端数は四捨五入する（税額の規則による）。
func TaxIncluded(price, taxPercent int) int {
	rate := float64(100+taxPercent) / 100
	amount := float64(price) * rate
	return int(math.Round(amount))
}
