package handler

type Service interface {
	Register(url string) (string, error)
	Resolve(id string) (string, error)
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

type Handler struct {
	service Service
}
