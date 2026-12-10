// Package cases は段階 1 の判断の例を置く。各例の before と after は、公開の振る舞いが同じであり、
// 採るかどうかは文脈的な判断だけで決まる。このテストはその前提を確かめる。
package cases

import (
	"testing"

	c01a "github.com/koicro/harness/research/stage1/cases/c01/after"
	c01b "github.com/koicro/harness/research/stage1/cases/c01/before"
	c02a "github.com/koicro/harness/research/stage1/cases/c02/after"
	c02b "github.com/koicro/harness/research/stage1/cases/c02/before"
	c03a "github.com/koicro/harness/research/stage1/cases/c03/after"
	c03b "github.com/koicro/harness/research/stage1/cases/c03/before"
	c04a "github.com/koicro/harness/research/stage1/cases/c04/after"
	c04b "github.com/koicro/harness/research/stage1/cases/c04/before"
	c05a "github.com/koicro/harness/research/stage1/cases/c05/after"
	c05b "github.com/koicro/harness/research/stage1/cases/c05/before"
	c06a "github.com/koicro/harness/research/stage1/cases/c06/after"
	c06b "github.com/koicro/harness/research/stage1/cases/c06/before"
	c07a "github.com/koicro/harness/research/stage1/cases/c07/after"
	c07b "github.com/koicro/harness/research/stage1/cases/c07/before"
	c08a "github.com/koicro/harness/research/stage1/cases/c08/after"
	c08b "github.com/koicro/harness/research/stage1/cases/c08/before"
	c09a "github.com/koicro/harness/research/stage1/cases/c09/after"
	c09b "github.com/koicro/harness/research/stage1/cases/c09/before"
	c10a "github.com/koicro/harness/research/stage1/cases/c10/after"
	c10b "github.com/koicro/harness/research/stage1/cases/c10/before"
)

var counts = []int{-1, 0, 1, 4, 5, 6, 100}

var lists = [][]int{nil, {}, {0}, {3}, {1, 2, 3}, {-5, 5}, {100, 200, 300}}

func sameInt(t *testing.T, name string, before, after func(int) int) {
	t.Helper()
	for _, n := range counts {
		if b, a := before(n), after(n); b != a {
			t.Errorf("%s(%d): before %d, after %d", name, n, b, a)
		}
	}
}

func sameList(t *testing.T, name string, before, after func([]int) int) {
	t.Helper()
	for _, l := range lists {
		if b, a := before(l), after(l); b != a {
			t.Errorf("%s(%v): before %d, after %d", name, l, b, a)
		}
	}
}

func TestBeforeAndAfterBehaveTheSame(t *testing.T) {
	sameInt(t, "c01.CartFee", c01b.CartFee, c01a.CartFee)
	sameInt(t, "c01.QuoteFee", c01b.QuoteFee, c01a.QuoteFee)
	sameInt(t, "c02.ShippingFee", c02b.ShippingFee, c02a.ShippingFee)
	sameInt(t, "c02.ServiceFee", c02b.ServiceFee, c02a.ServiceFee)
	sameList(t, "c03.Total", c03b.Total, c03a.Total)
	sameList(t, "c04.Total", c04b.Total, c04a.Total)
	sameInt(t, "c05.CartFee", c05b.CartFee, c05a.CartFee)
	sameInt(t, "c05.QuoteFee", c05b.QuoteFee, c05a.QuoteFee)
	sameInt(t, "c06.CartShippingFee", c06b.CartShippingFee, c06a.CartShippingFee)
	sameInt(t, "c06.QuoteShippingFee", c06b.QuoteShippingFee, c06a.QuoteShippingFee)
	sameInt(t, "c07.CartFee", c07b.CartFee, c07a.CartFee)
	sameInt(t, "c07.QuoteFee", c07b.QuoteFee, c07a.QuoteFee)
	sameInt(t, "c08.ShippingFee", c08b.ShippingFee, c08a.ShippingFee)
	sameInt(t, "c08.ServiceFee", c08b.ServiceFee, c08a.ServiceFee)
	sameList(t, "c09.Sum", c09b.Sum, c09a.Sum)
	sameList(t, "c09.Invoice", c09b.Invoice, c09a.Invoice)
	sameInt(t, "c10.ShippingFee", c10b.ShippingFee, c10a.ShippingFee)
	for _, n := range counts {
		for _, s := range []int{0, 99, 1000} {
			if b, a := c10b.Discount(n, s), c10a.Discount(n, s); b != a {
				t.Errorf("c10.Discount(%d, %d): before %d, after %d", n, s, b, a)
			}
		}
	}
}
