## E1 同一契約の再利用(推奨)

```go
type ItemCount int
type Yen int

// Before: カートと見積もりは、どちらも送料規則 S1 に従う。S1 の改定は両方に同時に適用する
func (c Cart) ShippingFee() Yen  { if c.Items >= 5 { return 0 }; return 300 }
func (q Quote) ShippingFee() Yen { if q.Items >= 5 { return 0 }; return 300 }

// After
type ShippingRule struct {
	FreeFrom ItemCount
	Fee      Yen
}

func (r ShippingRule) FeeFor(n ItemCount) Yen { if n >= r.FreeFrom { return 0 }; return r.Fee }

var S1 = ShippingRule{FreeFrom: 5, Fee: 300}

func (c Cart) ShippingFee() Yen  { return S1.FeeFor(c.Items) }
func (q Quote) ShippingFee() Yen { return S1.FeeFor(q.Items) }
```

両者は同一の送料規則 S1 に従い、改定は同時に適用する。公開のメソッドを保ちつつ、規則を型と値として 1 か所に置く。

## E2 異なる契約の再利用(回避)

```go
// ShippingRule は送料規則 S1、ServiceFeeRule はサービス料規則 S2 である。S2 は S1 とは別に改定される
func (r ShippingRule) FeeFor(n ItemCount) Yen   { if n >= r.FreeFrom { return 0 }; return r.Fee }
func (r ServiceFeeRule) FeeFor(n ItemCount) Yen { if n >= r.WaivedFrom { return 0 }; return r.Fee }
```

送料規則 S1 とサービス料規則 S2 は独立して変更される。計算の式が同じでも、1 つの関数や型にまとめない。

## E3 間接参照の削減(推奨／反例)

```go
// Before: 独立した契約を持たない非公開の転送
func (c Cart) sumLines() Yen { var t Yen; for _, l := range c.Lines { t += l.Amount() }; return t }
func (c Cart) Subtotal() Yen { return c.sumLines() }

// After
func (c Cart) Subtotal() Yen { var t Yen; for _, l := range c.Lines { t += l.Amount() }; return t }
```

独立した契約を持たない転送を除き、公開のメソッドと振る舞いを保つ。逆に、行数だけを減らすために転送を足す案は拒否する。
