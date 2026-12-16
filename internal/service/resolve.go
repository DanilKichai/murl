package service

import "github.com/DanilKichai/murl/internal/model"

func (s *Service) Resolve(rec model.Record) (model.Record, error) {
	url, err := s.repository.Query(rec.ID)
	if err != nil {
		return model.Record{}, err
	}
	rec.URL = url
	return rec, nil
}
