package handler

import (
	"net/http"

	"github.com/DanilKichai/murl/internal/model"
)

func (hnd *Handler) Resolve(res http.ResponseWriter, req *http.Request) {
	record := model.Record{
		ID: req.PathValue("id"),
	}

	nrecord, err := hnd.service.Resolve(record)
	if err != nil {
		hnd.Invalid(res, req)

		return
	}

	res.Header().Set("Content-Type", "text/plain") // override default `text/plain; charset=utf-8` with `text/plain`
	res.Header().Set("Location", nrecord.URL)
	res.WriteHeader(http.StatusTemporaryRedirect)
}
