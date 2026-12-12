//go:build !total && !refuse && !explicit

package expenses

func (s *Service) splitStatuses(applicant EmployeeID, lines []Line, _ int64) ([]Status, error) {
	statuses := make([]Status, len(lines))
	for i, line := range lines {
		status, err := s.statusByAmount(applicant, line.Amount)
		if err != nil {
			return nil, err
		}
		statuses[i] = status
	}
	return statuses, nil
}
