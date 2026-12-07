package controllers_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
)

const envPath = "/api/v1/users/me/profile"

// envVerifier accepts the token "good" and maps it to one user id.
type envVerifier struct{ userID string }

func (v envVerifier) VerifyAccessToken(token string) (string, error) {
	if token == "good" {
		return v.userID, nil
	}
	return "", errors.New("bad token")
}

// Feature: profile-and-skills-management, Property 10: Response safety and envelope
//
// For any request to the profile route, the body decodes as an envelope, never
// contains password_hash, and an unsupported method gets 405 with Allow.
//
// **Validates: Requirements 2.5, 8.2, 8.3**
func TestEnvelope_ProfileResponseSafety(t *testing.T) {
	methods := []string{
		http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodHead, http.MethodOptions,
	}
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		username := "edwin"
		userID := repo.AddUser("Edwin", "C", &username, "e@x.com")
		repo.AddSkill(userID, repositories.SkillRef{ID: 1, Name: "Go", Type: "language"}, "basic", true)
		if rapid.Bool().Draw(t, "repo fails") {
			repo.SetError(errors.New("db down: password_hash leaked?"))
		}
		mux := http.NewServeMux()
		profile.RegisterRepository(repo, envVerifier{userID: userID})(mux)

		method := rapid.SampledFrom(methods).Draw(t, "method")
		auth := rapid.SampledFrom([]string{"none", "bad", "bearer", "cookie"}).Draw(t, "auth")
		jsonCT := rapid.Bool().Draw(t, "json content type")
		body := rapid.OneOf(
			rapid.String(),
			rapid.SampledFrom([]string{
				`{"first_name":"A","last_name":"B","username":"abc"}`,
				`{"password_hash":"x"}`, `{`, `null`, `[]`,
			}),
		).Draw(t, "body")

		req := httptest.NewRequest(method, envPath, strings.NewReader(body))
		if jsonCT {
			req.Header.Set("Content-Type", "application/json")
		}
		switch auth {
		case "bad":
			req.Header.Set("Authorization", "Bearer nope")
		case "bearer":
			req.Header.Set("Authorization", "Bearer good")
		case "cookie":
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "good"})
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		var env map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("not an envelope (%d): %v: %q", rec.Code, err, rec.Body.String())
		}
		for _, key := range []string{"success", "message", "data"} {
			if _, ok := env[key]; !ok {
				t.Fatalf("envelope lacks %q: %s", key, rec.Body)
			}
		}
		if strings.Contains(strings.ToLower(rec.Body.String()), "password_hash") {
			t.Fatalf("body leaks password_hash: %s", rec.Body)
		}
		authed := auth == "bearer" || (auth == "cookie" && jsonCT)
		if authed && method != http.MethodGet && method != http.MethodPut {
			if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") == "" {
				t.Fatalf("%s: want 405 with Allow, got %d %q", method, rec.Code, rec.Header().Get("Allow"))
			}
		}
		if auth == "none" || auth == "bad" {
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("want 401, got %d", rec.Code)
			}
		}
	})
}
