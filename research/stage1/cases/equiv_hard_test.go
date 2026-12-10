package cases

import (
	"testing"

	h01a "github.com/koicro/harness/research/stage1/cases/h01/after"
	h01b "github.com/koicro/harness/research/stage1/cases/h01/before"
	h02a "github.com/koicro/harness/research/stage1/cases/h02/after"
	h02b "github.com/koicro/harness/research/stage1/cases/h02/before"
	h03a "github.com/koicro/harness/research/stage1/cases/h03/after"
	h03b "github.com/koicro/harness/research/stage1/cases/h03/before"
	h04a "github.com/koicro/harness/research/stage1/cases/h04/after"
	h04b "github.com/koicro/harness/research/stage1/cases/h04/before"
	h05a "github.com/koicro/harness/research/stage1/cases/h05/after"
	h05b "github.com/koicro/harness/research/stage1/cases/h05/before"
	h06a "github.com/koicro/harness/research/stage1/cases/h06/after"
	h06b "github.com/koicro/harness/research/stage1/cases/h06/before"
	h07a "github.com/koicro/harness/research/stage1/cases/h07/after"
	h07b "github.com/koicro/harness/research/stage1/cases/h07/before"
	h08a "github.com/koicro/harness/research/stage1/cases/h08/after"
	h08b "github.com/koicro/harness/research/stage1/cases/h08/before"
	h09a "github.com/koicro/harness/research/stage1/cases/h09/after"
	h09b "github.com/koicro/harness/research/stage1/cases/h09/before"
	h10a "github.com/koicro/harness/research/stage1/cases/h10/after"
	h10b "github.com/koicro/harness/research/stage1/cases/h10/before"
)

var amounts = []int{-100, 0, 1, 99, 100, 250, 1000}

func TestHardCasesBeforeAndAfterBehaveTheSame(t *testing.T) {
	for _, n := range counts {
		for _, rate := range amounts {
			b := h01b.Reservation{Stay: h01b.NewStay(h01b.Nights(n)), NightRate: h01b.Yen(rate)}
			a := h01a.Reservation{Stay: h01a.NewStay(h01a.Nights(n)), NightRate: h01a.Yen(rate)}
			check(t, "h01.Reservation.Price", []int{n, rate}, int(b.Price()), int(a.Price()))
		}
	}
	for _, x := range amounts {
		check(t, "h02.Order.Total", x, int(h02b.Order{Subtotal: h02b.Yen(x)}.Total()), int(h02a.Order{Subtotal: h02a.Yen(x)}.Total()))
		check(t, "h03.GoldTier.PointsFor", x, int(h03b.GoldTier{}.PointsFor(h03b.Yen(x))), int(h03a.GoldTier{}.PointsFor(h03a.Yen(x))))
		check(t, "h03.SilverTier.PointsFor", x, int(h03b.SilverTier{}.PointsFor(h03b.Yen(x))), int(h03a.SilverTier{}.PointsFor(h03a.Yen(x))))
		for _, paid := range amounts {
			check(t, "h04.Refund.Amount", []int{x, paid}, int(h04b.Refund{Requested: h04b.Yen(x)}.Amount(h04b.Payment{Paid: h04b.Yen(paid)})), int(h04a.Refund{Requested: h04a.Yen(x)}.Amount(h04a.Payment{Paid: h04a.Yen(paid)})))
		}
	}
	for _, ls := range lines {
		var b5 []h05b.LineItem
		var a5 []h05a.LineItem
		var b6 []h06b.LineItem
		var a6 []h06a.LineItem
		for _, p := range ls {
			b5 = append(b5, h05b.LineItem{UnitPrice: h05b.Yen(p[0]), Quantity: h05b.ItemCount(p[1])})
			a5 = append(a5, h05a.LineItem{UnitPrice: h05a.Yen(p[0]), Quantity: h05a.ItemCount(p[1])})
			b6 = append(b6, h06b.LineItem{UnitPrice: h06b.Yen(p[0]), Quantity: h06b.ItemCount(p[1])})
			a6 = append(a6, h06a.LineItem{UnitPrice: h06a.Yen(p[0]), Quantity: h06a.ItemCount(p[1])})
		}
		check(t, "h05.Order.Total", ls, int(h05b.NewOrder("東京", b5).Total()), int(h05a.NewOrder("東京", a5).Total()))
		check(t, "h06.Order.Total", ls, int(h06b.NewOrder("東京", b6).Total()), int(h06a.NewOrder("東京", a6).Total()))
	}
	// h07 と h08 は、上限を超えて足したときの戻り値と行の数を比べる
	var c7b h07b.Cart
	var c7a h07a.Cart
	var c8bb h08b.Cart
	var c8a h08a.Cart
	for i := 0; i < 5; i++ {
		e7b := h07b.AddToCart(&c7b, h07b.LineItem{UnitPrice: 100, Quantity: 1})
		e7a := h07a.AddToCart(&c7a, h07a.LineItem{UnitPrice: 100, Quantity: 1})
		check(t, "h07.AddToCart の失敗", i, e7b != nil, e7a != nil)
		check(t, "h07.Cart.Len", i, c7b.Len(), c7a.Len())
		e8b := h08b.AddToCart(&c8bb, h08b.LineItem{UnitPrice: 100, Quantity: 1})
		e8a := h08a.AddToCart(&c8a, h08a.LineItem{UnitPrice: 100, Quantity: 1})
		check(t, "h08.AddToCart の失敗", i, e8b != nil, e8a != nil)
		check(t, "h08.Cart.Len", i, c8bb.Len(), c8a.Len())
	}
	for _, bal := range amounts {
		for _, w := range amounts {
			b9, a9 := h09b.NewAccount(bal), h09a.NewAccount(h09a.Yen(bal))
			e9b, e9a := b9.Withdraw(w), a9.Withdraw(h09a.Yen(w))
			check(t, "h09.Withdraw の結果", []int{bal, w}, errName(e9b, h09b.ErrInvalidAmount, h09b.ErrInsufficient), errName(e9a, h09a.ErrInvalidAmount, h09a.ErrInsufficient))
			check(t, "h09.Balance", []int{bal, w}, b9.Balance(), int(a9.Balance()))
			b10, a10 := h10b.NewAccount(h10b.Yen(bal)), h10a.NewAccount(bal)
			e10b, e10a := b10.Withdraw(h10b.Yen(w)), a10.Withdraw(w)
			check(t, "h10.Withdraw の結果", []int{bal, w}, errName(e10b, h10b.ErrInvalidAmount, h10b.ErrInsufficient), errName(e10a, h10a.ErrInvalidAmount, h10a.ErrInsufficient))
			check(t, "h10.Balance", []int{bal, w}, int(b10.Balance()), a10.Balance())
		}
	}
}

func errName(err, invalid, insufficient error) string {
	switch err {
	case nil:
		return "ok"
	case invalid:
		return "invalid"
	case insufficient:
		return "insufficient"
	}
	return "other"
}
