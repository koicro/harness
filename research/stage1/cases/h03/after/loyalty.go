package loyalty

// Yen は日本円の金額である。
type Yen int

// Points はポイントの数である。
type Points int

// pointsAt は、支払額 a の 100 円ごとに rate ポイントを付けたときのポイントを返す。
func pointsAt(a Yen, rate int) Points { return Points(int(a/100) * rate) }

// GoldTier はゴールド会員の付与の規則である。100 円ごとに 3 ポイントを付ける。
type GoldTier struct{}

// PointsFor は支払額 a に付けるポイントを返す。
func (GoldTier) PointsFor(a Yen) Points { return pointsAt(a, 3) }

// SilverTier はシルバー会員の付与の規則である。100 円ごとに 2 ポイントを付ける。
type SilverTier struct{}

// PointsFor は支払額 a に付けるポイントを返す。
func (SilverTier) PointsFor(a Yen) Points { return pointsAt(a, 2) }
