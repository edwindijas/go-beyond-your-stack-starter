package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/services"
)

// Feature: go-feature-based-backend-init, Property 12: Route-specific middleware applies only to its own route group
// Validates: Requirements 11.3
func TestPropRouteScopedMiddlewareAppliesOnlyToOwnGroup(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		headerName := "X-Marker-" + rapid.StringMatching(`[A-Za-z]{1,10}`).Draw(t, "headerName")
		headerValue := rapid.StringMatching(`[A-Za-z0-9]{1,16}`).Draw(t, "headerValue")
		otherPath := "/other/" + rapid.StringMatching(`[a-z]{1,10}`).Draw(t, "otherPath")

		marker := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(headerName, headerValue)
				next.ServeHTTP(w, r)
			})
		}

		controller := controllers.NewStatusController(
			services.NewStatusService(repositories.NewInMemoryStatusRepository()))

		mux := http.NewServeMux()
		Register(mux, controller, middleware.Middleware(marker))
		mux.HandleFunc(otherPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, statusPath, nil))
		if got := rec.Header().Get(headerName); got != headerValue {
			t.Fatalf("status route: marker header %q = %q, want %q", headerName, got, headerValue)
		}

		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, otherPath, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("other route: status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get(headerName); got != "" {
			t.Fatalf("other route: unexpected marker header %q = %q", headerName, got)
		}
	})
}
