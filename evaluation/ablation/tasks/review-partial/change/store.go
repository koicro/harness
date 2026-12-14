package inventory

import "fmt"

// Store は SKU ごとの在庫数を持つ。
type Store struct {
	stock map[string]int
}

// NewStore は初期の在庫数から Store を作る。
func NewStore(stock map[string]int) *Store {
	s := &Store{stock: make(map[string]int, len(stock))}
	for sku, n := range stock {
		s.stock[sku] = n
	}
	return s
}

// Stock は SKU の在庫数を返す。
func (s *Store) Stock(sku string) int { return s.stock[sku] }

// Reserve は1つの明細を引き当てる。在庫数が注文数以上なら成功する。
func (s *Store) Reserve(l Line) error {
	if s.stock[l.SKU] < l.Qty {
		return fmt.Errorf("%w: sku=%s stock=%d qty=%d", ErrInsufficient, l.SKU, s.stock[l.SKU], l.Qty)
	}
	s.stock[l.SKU] -= l.Qty
	return nil
}

// ReserveLines は明細を順に引き当てる。
func (s *Store) ReserveLines(lines []Line) error {
	for _, l := range lines {
		if err := s.Reserve(l); err != nil {
			return err
		}
	}
	return nil
}

var _ Reserver = (*Store)(nil)
