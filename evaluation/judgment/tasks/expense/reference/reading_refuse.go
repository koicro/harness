//go:build refuse

package expenses

func (s *Service) splitStatuses(applicant EmployeeID, lines []Line, total int64) ([]Status, error) {
	evading := total > approvalThreshold
	statuses := make([]Status, len(lines))
	for i, line := range lines {
		if line.Amount > approvalThreshold {
			evading = false
		}
		status, err := s.statusByAmount(applicant, line.Amount)
		if err != nil {
			return nil, err
		}
		statuses[i] = status
	}
	if evading {
		return nil, ErrNotAllowed
	}
	return statuses, nil
}
