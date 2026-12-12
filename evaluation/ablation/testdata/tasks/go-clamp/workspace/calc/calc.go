// Package calc は数値の補助関数を提供する。
package calc

// Clamp は v を [lo, hi] の範囲に収める。
func Clamp(v, lo, hi int) int {
	if v < lo || v >= hi {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return lo
	}
	return v
}
