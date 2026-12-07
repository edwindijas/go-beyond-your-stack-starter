package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireJSONContentType(t *testing.T) {
	tests := []struct {
		name   string
		method string
		ct     string
		cookie bool
		want   int
	}{
		{"cookie post json", http.MethodPost, "application/json", true, 200},
		{"cookie post json charset upper", http.MethodPost, "Application/JSON; charset=utf-8", true, 200},
		{"cookie post empty", http.MethodPost, "", true, 415},
		{"cookie put form", http.MethodPut, "application/x-www-form-urlencoded", true, 415},
		{"cookie delete text", http.MethodDelete, "text/plain", true, 415},
		{"cookie get text", http.MethodGet, "text/plain", true, 200},
		{"bearer post empty", http.MethodPost, "", false, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := RequireJSONContentType()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			req := httptest.NewRequest(tt.method, "/", nil)
			if tt.ct != "" {
				req.Header.Set("Content-Type", tt.ct)
			}
			req = req.WithContext(context.WithValue(req.Context(), viaCookieKey{}, tt.cookie))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
