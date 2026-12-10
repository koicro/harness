package fee

func shippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

func CartShippingFee(n int) int { return shippingFee(n) }

func QuoteShippingFee(n int) int { return shippingFee(n) }
