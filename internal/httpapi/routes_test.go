package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"adder/internal/httpapi/handler"
	"adder/internal/service"
)

func TestRouter(t *testing.T) {
	router := NewRouter(handler.NewSumHandler(service.NewSumService()))

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "adds numbers end to end", method: http.MethodPost, path: "/add", body: `{"numbers":[2,3]}`, wantStatus: http.StatusOK, wantBody: `{"result":5}`},
		{name: "rejects GET", method: http.MethodGet, path: "/add", wantStatus: http.StatusMethodNotAllowed},
		{name: "unknown path", method: http.MethodPost, path: "/subtract", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Fatalf("body = %s, want %s", rec.Body, tt.wantBody)
			}
		})
	}
}
