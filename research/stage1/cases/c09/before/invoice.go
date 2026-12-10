package invoice

// Sum は items の合計を返す。
func Sum(items []int) int {
	sum := 0
	for _, v := range items {
		sum += v
	}
	return sum
}

// billable は請求規則 B1 の対象額を返す。B1 は商品の合計とは別に改定される(現在は商品の合計と同じ)。
func billable(items []int) int { return Sum(items) }

// Invoice は請求額を返す。
func Invoice(items []int) int { return billable(items) }
