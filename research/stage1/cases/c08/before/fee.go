package fee

func ShippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

func ServiceFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}
