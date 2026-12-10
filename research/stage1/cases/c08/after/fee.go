package fee

func freeFromFive(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

func ShippingFee(n int) int { return freeFromFive(n) }

func ServiceFee(n int) int { return freeFromFive(n) }
