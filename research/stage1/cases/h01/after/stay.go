package stay

// Nights は泊数である。
type Nights int

// Yen は日本円の金額である。
type Yen int

// Stay は宿泊の期間で、泊数を持つ。
type Stay struct{ nights Nights }

// NewStay は泊数 n の宿泊を返す。
func NewStay(n Nights) Stay { return Stay{nights: n} }

// Nights は泊数を返す。
func (s Stay) Nights() Nights { return s.nights }

// Reservation は 1 室の予約である。
type Reservation struct {
	Stay      Stay
	NightRate Yen
}

// Price は予約の料金を返す。
func (r Reservation) Price() Yen { return r.NightRate * Yen(r.Stay.Nights()) }
