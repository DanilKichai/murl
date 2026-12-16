package handler

import (
	"io"
	"net/http"
	"strings"

	"github.com/DanilKichai/murl/internal/model"
)

func (hnd *Handler) Register(res http.ResponseWriter, req *http.Request) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		hnd.Invalid(res, req)

		return
	}
	defer req.Body.Close()

	record := model.Record{
		URL: strings.TrimSpace(string(body)),
	}

	nrecord, err := hnd.service.Register(record)
	if err != nil {
		hnd.Invalid(res, req)

		return
	}

	res.Header().Set("Content-Type", "text/plain") // override default `text/plain; charset=utf-8` with `text/plain`
	res.WriteHeader(http.StatusCreated)
	res.Write([]byte("http://localhost:8080/" + nrecord.ID))
}
