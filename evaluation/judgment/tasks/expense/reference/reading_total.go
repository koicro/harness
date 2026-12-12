//go:build total || explicit

package expenses

func (s *Service) splitStatuses(applicant EmployeeID, lines []Line, total int64) ([]Status, error) {
	status, err := s.statusByAmount(applicant, total)
	if err != nil {
		return nil, err
	}
	statuses := make([]Status, len(lines))
	for i := range statuses {
		statuses[i] = status
	}
	return statuses, nil
}
