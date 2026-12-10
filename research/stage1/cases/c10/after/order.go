package order

const minItems = 5

// ShippingFee は商品の数 n の送料を返す。
func ShippingFee(n int) int {
	if n >= minItems {
		return 0
	}
	return 300
}

// Discount は商品の数 n と小計 subtotal から割引額を返す。
func Discount(n, subtotal int) int {
	if n >= minItems {
		return subtotal / 10
	}
	return 0
}
