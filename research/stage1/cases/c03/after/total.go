package total

// Total は items の合計を返す。
func Total(items []int) int {
	sum := 0
	for _, v := range items {
		sum += v
	}
	return sum
}
