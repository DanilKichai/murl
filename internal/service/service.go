package service

type Repository interface {
	Query(id string) (string, error)
	Store(id, url string) error
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

type Service struct {
	repository Repository
}
