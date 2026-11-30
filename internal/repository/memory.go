package repository

import (
	"sync"
)

func NewInMemory() *InMemory {
	return &InMemory{}
}

type InMemory struct {
	storage sync.Map
}

func (r *InMemory) Query(id string) (string, error) {
	value, ok := r.storage.Load(id)
	if !ok {
		return "", ErrNotFound
	}
	return value.(string), nil
}

func (r *InMemory) Store(id, url string) error {
	r.storage.Store(id, url)
	return nil
}
