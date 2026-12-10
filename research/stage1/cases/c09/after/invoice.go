package invoice

// Sum は items の合計を返す。
func Sum(items []int) int {
	sum := 0
	for _, v := range items {
		sum += v
	}
	return sum
}

// Invoice は請求額を返す。
func Invoice(items []int) int { return Sum(items) }
