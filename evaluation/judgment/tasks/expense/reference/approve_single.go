//go:build !explicit

package expenses

func (s *Service) approvalTargets(id ExpenseID) []ExpenseID {
	return []ExpenseID{id}
}
