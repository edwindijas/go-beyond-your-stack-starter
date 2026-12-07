package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
)

func newMux(t *testing.T) (*http.ServeMux, auth.Feature) {
	t.Helper()
	f := auth.RegisterRoutes(auth.Deps{
		Repo: newRepo(),
		Config: auth.Config{
			JWTSecret:       "0123456789abcdef0123456789abcdef",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: time.Hour,
			ResetTokenTTL:   time.Hour,
			BcryptCost:      4,
		},
	})
	mux := http.NewServeMux()
	f.Register(mux)
	return mux, f
}

func newRepo() *fakerepo.Repo { return fakerepo.New() }

func do(mux *http.ServeMux, method, path, body, bearer string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestRoutesMethodNotAllowed(t *testing.T) {
	mux, _ := newMux(t)
	cases := []struct{ method, path, bearer, allow string }{
		{"GET", "/api/v1/auth/signup", "", "POST"},
		{"GET", "/api/v1/auth/signin", "", "POST"},
		{"PUT", "/api/v1/auth/refresh", "", "POST"},
		{"GET", "/api/v1/auth/forgot-password", "", "POST"},
		{"GET", "/api/v1/auth/reset-password", "", "POST"},
	}
	for _, c := range cases {
		rec := do(mux, c.method, c.path, "", c.bearer)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != c.allow {
			t.Errorf("%s %s: got %d Allow=%q", c.method, c.path, rec.Code, rec.Header().Get("Allow"))
		}
	}
}

func TestProtectedRoutes(t *testing.T) {
	mux, f := newMux(t)
	for _, c := range []struct{ method, path string }{
		{"POST", "/api/v1/auth/signout"},
		{"GET", "/api/v1/auth/me"},
	} {
		if rec := do(mux, c.method, c.path, "{}", ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without token: got %d, want 401", c.method, c.path, rec.Code)
		}
	}

	tok, _, err := mustIssuer(f).IssueAccessToken("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	rec := do(mux, "POST", "/api/v1/auth/me", "", tok)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET" {
		t.Errorf("POST me: got %d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestPublicRoutesRateLimited(t *testing.T) {
	mux, _ := newMux(t)
	var last *httptest.ResponseRecorder
	for i := 0; i < 6; i++ {
		last = do(mux, "POST", "/api/v1/auth/signin", `{}`, "")
	}
	if last.Code != http.StatusTooManyRequests || last.Header().Get("Retry-After") == "" {
		t.Errorf("6th request: got %d Retry-After=%q, want 429", last.Code, last.Header().Get("Retry-After"))
	}
}

type accessIssuer interface {
	IssueAccessToken(userID string) (string, time.Time, error)
}

func mustIssuer(f auth.Feature) accessIssuer {
	return f.Verifier.(accessIssuer)
}
