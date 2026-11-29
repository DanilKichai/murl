package main

import (
	"net/http"

	"github.com/DanilKichai/murl/internal/handler"
	"github.com/DanilKichai/murl/internal/repository"
	"github.com/DanilKichai/murl/internal/service"
)

func main() {
	repo := repository.NewInMemory()

	svc := service.NewService(repo)

	hnd := handler.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc(`POST /{$}`, hnd.Register)
	mux.HandleFunc(`GET /{id}`, hnd.Resolve)
	mux.HandleFunc(`/`, hnd.Invalid)

	err := http.ListenAndServe(`:8080`, mux)
	if err != nil {
		panic(err)
	}
}
