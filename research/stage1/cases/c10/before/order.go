package order

// 送料が無料になる商品の数。
const freeShippingMinItems = 5

// まとめ買いの割引が付く商品の数。
const bulkDiscountMinItems = 5

// ShippingFee は商品の数 n の送料を返す。
func ShippingFee(n int) int {
	if n >= freeShippingMinItems {
		return 0
	}
	return 300
}

// Discount は商品の数 n と小計 subtotal から割引額を返す。
func Discount(n, subtotal int) int {
	if n >= bulkDiscountMinItems {
		return subtotal / 10
	}
	return 0
}
