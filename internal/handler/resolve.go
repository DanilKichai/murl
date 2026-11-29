package handler

import (
	"net/http"
)

func (hnd *Handler) Resolve(res http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")

	url, err := hnd.service.Resolve(id)
	if err != nil {
		hnd.Invalid(res, req)

		return
	}

	res.Header().Set("Content-Type", "text/plain") // override default `text/plain; charset=utf-8` with `text/plain`
	res.Header().Set("Location", url)
	res.WriteHeader(http.StatusTemporaryRedirect)
}
