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

func TestFreeShipping(t *testing.T) {
	cases := []struct {
		name string
		o    Order
		want int
	}{
		{"5,000円ちょうど", Order{Items: []Item{{"本", 5000, 1}}, Prefecture: "東京都"}, 0},
		{"4,999円", Order{Items: []Item{{"本", 4999, 1}}, Prefecture: "東京都"}, 800},
		{"沖縄県で6,000円", Order{Items: []Item{{"本", 3000, 2}}, Prefecture: "沖縄県"}, 0},
	}
	for _, c := range cases {
		if got := ShippingFee(c.o); got != c.want {
			t.Errorf("%s: ShippingFee = %d, want %d", c.name, got, c.want)
		}
	}
}
