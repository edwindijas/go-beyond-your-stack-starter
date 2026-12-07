package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Validates: Requirements 20.1
// All seven auth routes and five user skills routes are registered through
// the real wiring: none of them falls through to the 404 route-not-found
// envelope. Requests are crafted to be rejected before any database access
// (no token on protected routes, a malformed body on public ones).
func TestAllAuthAndUserSkillsRoutesRegistered(t *testing.T) {
	h := newTestApp(t).handler
	routes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/auth/signup"},
		{http.MethodPost, "/api/v1/auth/signin"},
		{http.MethodPost, "/api/v1/auth/refresh"},
		{http.MethodPost, "/api/v1/auth/forgot-password"},
		{http.MethodPost, "/api/v1/auth/reset-password"},
		{http.MethodPost, "/api/v1/auth/signout"},
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodGet, "/api/v1/users/me/skills"},
		{http.MethodPost, "/api/v1/users/me/skills"},
		{http.MethodGet, "/api/v1/users/me/skills/1"},
		{http.MethodPut, "/api/v1/users/me/skills/1"},
		{http.MethodDelete, "/api/v1/users/me/skills/1"},
		{http.MethodGet, "/api/v1/users/me/skills/available"},
		{http.MethodGet, "/api/v1/users/me/profile"},
		{http.MethodPut, "/api/v1/users/me/profile"},
	}
	for _, r := range routes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			req := httptest.NewRequest(r.method, r.path, strings.NewReader("not json"))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code == http.StatusNotFound {
				t.Fatalf("status = 404, route is not registered")
			}
			if rec.Code >= 500 {
				t.Fatalf("status = %d, want a client-error or success response", rec.Code)
			}
		})
	}
}

// Validates: Requirements 20.5
// The existing skills routes keep their behavior once auth and user_skills
// are registered alongside them: reads work without a token, unsupported
// methods return the 405 envelope with an Allow header, and missing skills
// return the 404 envelope.
func TestSkillsRoutesUnchangedByAuthWiring(t *testing.T) {
	repo := &fakeSkillsRepo{}
	root, err := repo.Create(context.Background(), "Programming", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(context.Background(), "Go", &root.ID); err != nil {
		t.Fatal(err)
	}
	h := buildHandler(repo, nil, testAuthConfig())

	for _, path := range []string{"/api/skills/1", "/api/skills/1/children"} {
		rec := serve(h, http.MethodGet, path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200 without a token", path, rec.Code)
		}
		if env := decodeEnvelope(t, rec); !env.Success {
			t.Errorf("GET %s success = false", path)
		}
	}

	rec := serve(h, http.MethodGet, "/api/skills/999")
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /api/skills/999 status = %d, want 404", rec.Code)
	}
	if env := decodeEnvelope(t, rec); env.Success {
		t.Error("GET /api/skills/999 success = true, want false")
	}

	rec = serve(h, http.MethodPatch, "/api/skills")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PATCH /api/skills status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "GET, POST" {
		t.Errorf("Allow = %q, want %q", got, "GET, POST")
	}
	if env := decodeEnvelope(t, rec); env.Success {
		t.Error("PATCH /api/skills success = true, want false")
	}
}
