package handler

import "github.com/DanilKichai/murl/internal/model"

type Service interface {
	Register(record model.Record) (model.Record, error)
	Resolve(record model.Record) (model.Record, error)
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

type Handler struct {
	service Service
}
