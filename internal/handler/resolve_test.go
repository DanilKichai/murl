package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DanilKichai/murl/internal/model"
	"github.com/go-openapi/testify/assert"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name             string
		method           string
		id               string
		setupMock        func(m *MockService)
		expectedStatus   int
		expectedLocation string
	}{
		{
			name:   "resolve existing URL",
			method: http.MethodGet,
			id:     "knmTzCGp",
			setupMock: func(m *MockService) {
				m.EXPECT().
					Resolve(model.Record{ID: "knmTzCGp"}).
					Return(model.Record{ID: "knmTzCGp", URL: "https://google.com"}, nil).
					Once()
			},
			expectedStatus:   http.StatusTemporaryRedirect,
			expectedLocation: "https://google.com",
		},
		{
			name:   "URL not found",
			method: http.MethodGet,
			id:     "unknownID",
			setupMock: func(m *MockService) {
				m.EXPECT().
					Resolve(model.Record{ID: "unknownID"}).
					Return(model.Record{}, errors.New("not found")).
					Once()
			},
			expectedStatus:   http.StatusBadRequest,
			expectedLocation: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := NewMockService(t)
			tt.setupMock(mockSvc)

			hnd := NewHandler(mockSvc)

			req := httptest.NewRequest(tt.method, "/"+tt.id, nil)
			req.SetPathValue("id", tt.id) // на случай если хендлер читает ID через req.PathValue("id")
			rec := httptest.NewRecorder()

			hnd.Resolve(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			assert.Equal(t, tt.expectedStatus, res.StatusCode)
			if tt.expectedLocation != "" {
				assert.Equal(t, tt.expectedLocation, res.Header.Get("Location"))
			}
		})
	}
}
