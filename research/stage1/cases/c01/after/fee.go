package fee

// shippingFee は送料規則 S1 で送料を計算する。
func shippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

// CartFee はカートの送料を返す。送料規則 S1 に従う。
func CartFee(n int) int { return shippingFee(n) }

// QuoteFee は見積もりの送料を返す。送料規則 S1 に従う。
func QuoteFee(n int) int { return shippingFee(n) }
