//go:build explicit

package expenses

func (s *Service) approvalTargets(id ExpenseID) []ExpenseID {
	purchase, ok := s.purchaseOf[id]
	if !ok {
		return []ExpenseID{id}
	}
	var targets []ExpenseID
	for _, other := range s.purchases[purchase] {
		if s.expenses[other-1].Status == StatusPending {
			targets = append(targets, other)
		}
	}
	return targets
}
