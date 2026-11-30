package service

func (s *Service) Register(url string) (string, error) {
	id, err := generateID()
	if err != nil {
		return "", err
	}

	err = s.repository.Store(id, url)
	if err != nil {
		return "", err
	}

	return id, nil
}
