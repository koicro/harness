package fee

func shippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

func CartFee(n int) int { return shippingFee(n) }

func QuoteFee(n int) int { return shippingFee(n) }
