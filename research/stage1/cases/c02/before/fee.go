package fee

// ShippingFee は送料を返す。送料規則 S1 に従う。
func ShippingFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}

// ServiceFee はサービス料を返す。サービス料規則 S2 に従う。S2 は S1 とは別に改定される。
func ServiceFee(n int) int {
	if n >= 5 {
		return 0
	}
	return 300
}
