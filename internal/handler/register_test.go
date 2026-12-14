package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DanilKichai/murl/internal/handler"
	"github.com/DanilKichai/murl/internal/model"
	"github.com/DanilKichai/murl/internal/repository"
	"github.com/DanilKichai/murl/internal/service"
	"github.com/go-openapi/testify/assert"
	"github.com/go-openapi/testify/require"
)

func TestHandler_Register(t *testing.T) {
	tests := []struct {
		name   string
		record model.Record
	}{
		{
			name: "register some URL",
			record: model.Record{
				URL: "https://www.google.com/",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hnd := handler.NewHandler(service.NewService(repository.NewInMemory()))

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.record.URL))
			rec := httptest.NewRecorder()

			hnd.Register(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			assert.Equal(t, res.StatusCode, http.StatusCreated)
			assert.Equal(t, res.Header.Get("Content-Type"), "text/plain")

			body, err := io.ReadAll(res.Body)
			require.Nil(t, err)

			assert.NotEmpty(t, strings.TrimSpace(string(body)))
		})
	}
}
