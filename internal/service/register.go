package service

import (
	"github.com/DanilKichai/murl/internal/model"
)

func (s *Service) Register(record model.Record) (model.Record, error) {
	id, err := generateID()
	if err != nil {
		return model.Record{}, err
	}

	err = s.repository.Store(id, record.URL)
	if err != nil {
		return model.Record{}, err
	}

	record.ID = id

	return record, nil
}
