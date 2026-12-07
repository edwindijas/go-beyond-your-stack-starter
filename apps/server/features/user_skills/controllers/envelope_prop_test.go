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
	userskills "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
)

const (
	envBase   = "/api/v1/users/me/skills"
	envUserID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
)

// envVerifier accepts the token "good" and maps it to envUserID.
type envVerifier struct{}

func (envVerifier) VerifyAccessToken(token string) (string, error) {
	if token == "good" {
		return envUserID, nil
	}
	return "", errors.New("bad token")
}

// envAllowed lists the methods each route supports.
var envAllowed = map[string][]string{
	envBase:                   {http.MethodGet, http.MethodPost},
	envBase + "/available":    {http.MethodGet},
	envBase + "/some-id":      {http.MethodGet, http.MethodPut, http.MethodDelete},
	envBase + "/" + envUserID: {http.MethodGet, http.MethodPut, http.MethodDelete},
}

// Feature: profile-and-skills-management, Property 10: Response safety and envelope
//
// For any request to a user_skills route, the body decodes as an envelope,
// never contains password_hash, and an unsupported method gets 405 with Allow.
//
// **Validates: Requirements 2.5, 8.2, 8.3**
func TestEnvelope_UserSkillsResponseSafety(t *testing.T) {
	methods := []string{
		http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodHead, http.MethodOptions,
	}
	paths := make([]string, 0, len(envAllowed))
	for p := range envAllowed {
		paths = append(paths, p)
	}
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		repo.RegisterSkill(1, "Go")
		if _, err := repo.SeedLocked(envUserID, 1, "basic"); err != nil {
			t.Fatalf("seed: %v", err)
		}
		if rapid.Bool().Draw(t, "repo fails") {
			repo.SetError(errors.New("db down: password_hash leaked?"))
		}
		mux := http.NewServeMux()
		userskills.RegisterRepository(repo, envVerifier{})(mux)

		path := rapid.SampledFrom(paths).Draw(t, "path")
		method := rapid.SampledFrom(methods).Draw(t, "method")
		auth := rapid.SampledFrom([]string{"none", "bad", "bearer", "cookie"}).Draw(t, "auth")
		jsonCT := rapid.Bool().Draw(t, "json content type")
		body := rapid.OneOf(
			rapid.String(),
			rapid.SampledFrom([]string{
				`{"skill_id":1,"skill_level":"basic"}`, `{"skill_level":"advanced"}`,
				`{"password_hash":"x"}`, `{`, `null`, `[]`,
			}),
		).Draw(t, "body")

		req := httptest.NewRequest(method, path, strings.NewReader(body))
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
		supported := false
		for _, m := range envAllowed[path] {
			supported = supported || m == method
		}
		authed := auth == "bearer" || (auth == "cookie" && jsonCT)
		if authed && !supported {
			if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") == "" {
				t.Fatalf("%s %s: want 405 with Allow, got %d %q", method, path, rec.Code, rec.Header().Get("Allow"))
			}
		}
		if auth == "none" || auth == "bad" {
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("want 401, got %d", rec.Code)
			}
		}
	})
}
