package service

func (s *Service) Resolve(id string) (string, error) {
	url, err := s.repository.Query(id)
	if err != nil {
		return "", err
	}
	return url, nil
}
