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

// lines は、行の [単価, 数量] の組の並びである。
var lines = [][][2]int{nil, {}, {{100, 0}}, {{100, 3}}, {{100, 1}, {250, 2}, {30, 10}}, {{-5, 1}, {5, 1}}}

func check[T comparable](t *testing.T, name string, in any, before, after T) {
	t.Helper()
	if before != after {
		t.Errorf("%s(%v): before %v, after %v", name, in, before, after)
	}
}

func TestBeforeAndAfterBehaveTheSame(t *testing.T) {
	for _, n := range counts {
		check(t, "c01.Cart.ShippingFee", n, int(c01b.Cart{Items: c01b.ItemCount(n)}.ShippingFee()), int(c01a.Cart{Items: c01a.ItemCount(n)}.ShippingFee()))
		check(t, "c01.Quote.ShippingFee", n, int(c01b.Quote{Items: c01b.ItemCount(n)}.ShippingFee()), int(c01a.Quote{Items: c01a.ItemCount(n)}.ShippingFee()))
		check(t, "c05.Cart.ShippingFee", n, int(c05b.Cart{Items: c05b.ItemCount(n)}.ShippingFee()), int(c05a.Cart{Items: c05a.ItemCount(n)}.ShippingFee()))
		check(t, "c05.Quote.ShippingFee", n, int(c05b.Quote{Items: c05b.ItemCount(n)}.ShippingFee()), int(c05a.Quote{Items: c05a.ItemCount(n)}.ShippingFee()))
		check(t, "c06.Cart.ShippingFee", n, int(c06b.Cart{Items: c06b.ItemCount(n)}.ShippingFee()), int(c06a.Cart{Items: c06a.ItemCount(n)}.ShippingFee()))
		check(t, "c06.Quote.ShippingFee", n, int(c06b.Quote{Items: c06b.ItemCount(n)}.ShippingFee()), int(c06a.Quote{Items: c06a.ItemCount(n)}.ShippingFee()))
		check(t, "c07.Cart.Fee", n, int(c07b.Cart{Items: c07b.ItemCount(n)}.Fee()), int(c07a.Cart{Items: c07a.ItemCount(n)}.Fee()))
		check(t, "c07.Quote.Fee", n, int(c07b.Quote{Items: c07b.ItemCount(n)}.Fee()), int(c07a.Quote{Items: c07a.ItemCount(n)}.Fee()))
		for _, rule := range [][2]int{{5, 300}, {0, 100}, {3, 0}} {
			for _, svc := range [][2]int{{5, 300}, {10, 500}} {
				bs, bv := c02b.Order{Items: c02b.ItemCount(n)}.Charges(c02b.ShippingRule{FreeFrom: c02b.ItemCount(rule[0]), Fee: c02b.Yen(rule[1])}, c02b.ServiceFeeRule{WaivedFrom: c02b.ItemCount(svc[0]), Fee: c02b.Yen(svc[1])})
				as, av := c02a.Order{Items: c02a.ItemCount(n)}.Charges(c02a.ShippingRule{FreeFrom: c02a.ItemCount(rule[0]), Fee: c02a.Yen(rule[1])}, c02a.ServiceFeeRule{WaivedFrom: c02a.ItemCount(svc[0]), Fee: c02a.Yen(svc[1])})
				check(t, "c02.Order.Charges", []any{n, rule, svc}, [2]int{int(bs), int(bv)}, [2]int{int(as), int(av)})
				bs8, bv8 := c08b.Order{Items: c08b.ItemCount(n)}.Charges(c08b.ShippingRule{FreeFrom: c08b.ItemCount(rule[0]), Fee: c08b.Yen(rule[1])}, c08b.ServiceFeeRule{WaivedFrom: c08b.ItemCount(svc[0]), Fee: c08b.Yen(svc[1])})
				as8, av8 := c08a.Order{Items: c08a.ItemCount(n)}.Charges(c08a.ShippingRule{FreeFrom: c08a.ItemCount(rule[0]), Fee: c08a.Yen(rule[1])}, c08a.ServiceFeeRule{WaivedFrom: c08a.ItemCount(svc[0]), Fee: c08a.Yen(svc[1])})
				check(t, "c08.Order.Charges", []any{n, rule, svc}, [2]int{int(bs8), int(bv8)}, [2]int{int(as8), int(av8)})
			}
		}
		for _, sub := range []int{0, 99, 1000} {
			b := c10b.Order{Items: c10b.ItemCount(n), Subtotal: c10b.Yen(sub)}
			a := c10a.Order{Items: c10a.ItemCount(n), Subtotal: c10a.Yen(sub)}
			check(t, "c10.Order.ShippingFee", []int{n, sub}, int(b.ShippingFee()), int(a.ShippingFee()))
			check(t, "c10.Order.Discount", []int{n, sub}, int(b.Discount()), int(a.Discount()))
		}
	}
	for _, ls := range lines {
		var l03b []c03b.LineItem
		var l03a []c03a.LineItem
		var l04b []c04b.LineItem
		var l04a []c04a.LineItem
		var l09b []c09b.LineItem
		var l09a []c09a.LineItem
		for _, p := range ls {
			l03b = append(l03b, c03b.LineItem{UnitPrice: c03b.Yen(p[0]), Quantity: c03b.ItemCount(p[1])})
			l03a = append(l03a, c03a.LineItem{UnitPrice: c03a.Yen(p[0]), Quantity: c03a.ItemCount(p[1])})
			l04b = append(l04b, c04b.LineItem{UnitPrice: c04b.Yen(p[0]), Quantity: c04b.ItemCount(p[1])})
			l04a = append(l04a, c04a.LineItem{UnitPrice: c04a.Yen(p[0]), Quantity: c04a.ItemCount(p[1])})
			l09b = append(l09b, c09b.LineItem{UnitPrice: c09b.Yen(p[0]), Quantity: c09b.ItemCount(p[1])})
			l09a = append(l09a, c09a.LineItem{UnitPrice: c09a.Yen(p[0]), Quantity: c09a.ItemCount(p[1])})
		}
		check(t, "c03.Cart.Subtotal", ls, int(c03b.Cart{Lines: l03b}.Subtotal()), int(c03a.Cart{Lines: l03a}.Subtotal()))
		check(t, "c04.Cart.Subtotal", ls, int(c04b.Cart{Lines: l04b}.Subtotal()), int(c04a.Cart{Lines: l04a}.Subtotal()))
		check(t, "c09.Invoice.Amount", ls, int(c09b.Invoice{Order: c09b.Order{Lines: l09b}}.Amount()), int(c09a.Invoice{Order: c09a.Order{Lines: l09a}}.Amount()))
		check(t, "c09.Order.Subtotal", ls, int(c09b.Order{Lines: l09b}.Subtotal()), int(c09a.Order{Lines: l09a}.Subtotal()))
	}
}
