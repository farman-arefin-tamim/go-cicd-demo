package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantStatus int
		wantBody   string
	}{
		{"health check", "/health", http.StatusOK, `{"status":"ok"}`},
		{"hello default", "/hello", http.StatusOK, `{"message":"Hello, World!"}`},
		{"hello with name", "/hello?name=Shamim", http.StatusOK, `{"message":"Hello, Shamim!"}`},
		{"unknown route", "/nope", http.StatusNotFound, "404 page not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()

			NewRouter().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			got := strings.TrimSpace(rec.Body.String())
			if got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}
