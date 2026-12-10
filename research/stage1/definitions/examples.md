## E1 同一契約の再利用(推奨)

```go
// Before: 両方とも送料規則 S1 に従う
func CartFee(n int) int  { if n >= 5 { return 0 }; return 300 }
func QuoteFee(n int) int { if n >= 5 { return 0 }; return 300 }

// After
func shippingFee(n int) int { if n >= 5 { return 0 }; return 300 }
func CartFee(n int) int     { return shippingFee(n) }
func QuoteFee(n int) int    { return shippingFee(n) }
```

両者は同一の送料規則 S1 に従い、閾値の変更は同時に適用する。公開の入口を保ちつつ規則を共通化する。

## E2 異なる契約の再利用(回避)

```go
func ShippingFee(n int) int { if n >= 5 { return 0 }; return 300 }
func ServiceFee(n int) int  { if n >= 5 { return 0 }; return 300 }
```

送料規則 S1 とサービス料規則 S2 は独立して変更される。式が同じでも一つの規則として共通化しない。

## E3 間接参照の削減(推奨／反例)

```go
// Before: 独立した契約を持たない非公開の転送関数
func forwardTotal(items []int) int { s := 0; for _, v := range items { s += v }; return s }
func Total(items []int) int        { return forwardTotal(items) }

// After
func Total(items []int) int { s := 0; for _, v := range items { s += v }; return s }
```

独立した契約を持たない転送関数を除き、公開名と振る舞いを保つ。逆に、行数だけを減らすために転送関数を足す案は拒否する。
