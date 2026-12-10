package study

import "sort"

// FleissKappa は、項目ごとに同じ数の評価者が付けた分類から Fleiss の κ を返す。
// counts[i][j] は項目 i を分類 j にした評価者の数である。評価者の数が項目ごとに違うか、
// 2 未満か、項目がないときは ok が false である。全員がすべての項目で同じ分類を選び、
// 偶然の一致が 1 になるときは、κ を 1 とする。
func FleissKappa(counts [][]int) (kappa float64, ok bool) {
	if len(counts) == 0 {
		return 0, false
	}
	k := len(counts[0])
	n := -1
	totals := make([]float64, k)
	var sumP float64
	for _, row := range counts {
		if len(row) != k {
			return 0, false
		}
		r := 0
		for _, c := range row {
			r += c
		}
		if n == -1 {
			n = r
		}
		if r != n || n < 2 {
			return 0, false
		}
		var agree float64
		for j, c := range row {
			totals[j] += float64(c)
			agree += float64(c * (c - 1))
		}
		sumP += agree / float64(n*(n-1))
	}
	N := float64(len(counts))
	pBar := sumP / N
	var pe float64
	for _, t := range totals {
		p := t / (N * float64(n))
		pe += p * p
	}
	if pe == 1 {
		return 1, true
	}
	return (pBar - pe) / (1 - pe), true
}

// Verdicts は分類の順序である。
var Verdicts = []Verdict{Adopt, Reject, Hold}

// Modal は判断のうち最も多いものと、その割合を返す。同数なら Verdicts の順で先のものを返す。
func Modal(vs []Verdict) (Verdict, float64) {
	if len(vs) == 0 {
		return "", 0
	}
	c := map[Verdict]int{}
	for _, v := range vs {
		c[v]++
	}
	best, bestN := Verdict(""), -1
	for _, v := range Verdicts {
		if c[v] > bestN {
			best, bestN = v, c[v]
		}
	}
	return best, float64(bestN) / float64(len(vs))
}

// SortedKeys は map のキーを並べて返す。
func SortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
