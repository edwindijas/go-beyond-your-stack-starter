package routes_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/routes"
)

type methodPropStub struct{}

func (methodPropStub) GetStatus(context.Context) (string, error) { return "ok", nil }

// Feature: go-feature-based-backend-init, Property 3: Non-GET requests to the status path always yield a 405 envelope
//
// **Validates: Requirements 3.7**
func TestPropNonGetMethodsYield405Envelope(t *testing.T) {
	mux := http.NewServeMux()
	routes.Register(mux, controllers.NewStatusController(methodPropStub{}))

	// RFC 7230 token characters, which httptest.NewRequest accepts.
	const tchar = "!#$%&'*+-.^_`|~0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	tokenGen := rapid.StringOfN(rapid.RuneFrom([]rune(tchar)), 1, 12, -1).
		Filter(func(s string) bool { return s != http.MethodGet })
	methodGen := rapid.OneOf(
		rapid.SampledFrom([]string{
			http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
			http.MethodDelete, http.MethodOptions, http.MethodTrace, http.MethodConnect,
		}),
		tokenGen,
	)

	rapid.Check(t, func(t *rapid.T) {
		method := methodGen.Draw(t, "method")

		req := httptest.NewRequest(method, "/api/status", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("method %q: status = %d, want 405", method, rec.Code)
		}
		var env struct {
			Success *bool `json:"success"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("method %q: body is not JSON: %v (%q)", method, err, rec.Body.String())
		}
		if env.Success == nil || *env.Success {
			t.Fatalf("method %q: envelope success = %v, want false", method, env.Success)
		}
	})
}
