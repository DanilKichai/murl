package handler

import "net/http"

func (hnd *Handler) Invalid(res http.ResponseWriter, req *http.Request) {
	res.WriteHeader(http.StatusBadRequest)
}
