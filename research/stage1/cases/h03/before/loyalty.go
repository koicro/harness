package loyalty

// Yen は日本円の金額である。
type Yen int

// Points はポイントの数である。
type Points int

// GoldTier はゴールド会員の付与の規則である。100 円ごとに 3 ポイントを付ける。
type GoldTier struct{}

// PointsFor は支払額 a に付けるポイントを返す。
func (GoldTier) PointsFor(a Yen) Points { return Points(a / 100 * 3) }

// SilverTier はシルバー会員の付与の規則である。100 円ごとに 2 ポイントを付ける。
type SilverTier struct{}

// PointsFor は支払額 a に付けるポイントを返す。
func (SilverTier) PointsFor(a Yen) Points { return Points(a / 100 * 2) }
