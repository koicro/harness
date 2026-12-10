package fee

func CartShippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

func QuoteShippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}
