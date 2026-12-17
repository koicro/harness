package checkout

import "testing"

func TestTotal(t *testing.T) {
	cases := []struct {
		name string
		o    Order
		want int
	}{
		{"本州", Order{Items: []Item{{"本", 1500, 2}}, Prefecture: "東京都"}, 3800},
		{"北海道", Order{Items: []Item{{"本", 1500, 1}}, Prefecture: "北海道"}, 2700},
		{"ポイント利用", Order{Items: []Item{{"本", 1500, 2}}, Points: 500, Prefecture: "東京都"}, 3300},
		{"ポイントは送料に使えない", Order{Items: []Item{{"本", 1000, 1}}, Points: 5000, Prefecture: "東京都"}, 800},
	}
	for _, c := range cases {
		if got := Total(c.o); got != c.want {
			t.Errorf("%s: Total = %d, want %d", c.name, got, c.want)
		}
	}
}
