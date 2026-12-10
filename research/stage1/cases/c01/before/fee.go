package fee

// CartFee はカートの送料を返す。送料規則 S1 に従う。
func CartFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

// QuoteFee は見積もりの送料を返す。送料規則 S1 に従う。
func QuoteFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}
