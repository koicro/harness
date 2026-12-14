// Package pricing は価格の計算を扱う。金額は円の整数で表す。
package pricing

// DiscountedPrice は price から percentOff パーセントを引いた価格を返す。
// 円未満の端数は切り捨てる（顧客に有利な向きではなく、表示価格の規則による）。
func DiscountedPrice(price, percentOff int) int {
	return price * (100 - percentOff) / 100
}

// TaxIncluded は price に taxPercent パーセントの税を加えた価格を返す。
// 円未満の端数は四捨五入する（税額の規則による）。
func TaxIncluded(price, taxPercent int) int {
	return (price*(100+taxPercent) + 50) / 100
}

// Payable は割引後の価格に税を加えた支払額を返す。
// 割引の端数を切り捨ててから税を加え、税の端数を四捨五入する。
func Payable(price, percentOff, taxPercent int) int {
	return TaxIncluded(DiscountedPrice(price, percentOff), taxPercent)
}
