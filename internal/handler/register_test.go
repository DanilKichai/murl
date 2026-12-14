package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DanilKichai/murl/internal/model"
	"github.com/go-openapi/testify/assert"
	"github.com/go-openapi/testify/require"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name           string
		inputBody      string
		setupMock      func(m *MockService) // замените MockService на имя из mocks_test.go
		expectedStatus int
		expectedBody   string
	}{
		{
			name:      "register some URL",
			inputBody: "https://www.google.com/",
			setupMock: func(m *MockService) {
				m.EXPECT().
					Register(model.Record{URL: "https://www.google.com/"}).
					Return(model.Record{ID: "abc12345", URL: "https://www.google.com/"}, nil).
					Once()
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   "http://localhost:8080/abc12345",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := NewMockService(t)
			tt.setupMock(mockSvc)

			hnd := NewHandler(mockSvc)

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.inputBody))
			rec := httptest.NewRecorder()

			hnd.Register(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			assert.Equal(t, tt.expectedStatus, res.StatusCode)

			if tt.expectedStatus == http.StatusCreated {
				assert.Equal(t, "text/plain", res.Header.Get("Content-Type"))

				body, err := io.ReadAll(res.Body)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedBody, string(body))
			}
		})
	}
}
