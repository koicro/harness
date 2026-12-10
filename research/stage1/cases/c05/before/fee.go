package fee

func CartFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

func QuoteFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}
