package learningpaths_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	learningpaths "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

const httpUser = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

type httpVerifier struct{}

func (httpVerifier) VerifyAccessToken(token string) (string, error) {
	if token == "good" {
		return httpUser, nil
	}
	return "", errors.New("bad token")
}

type stubRepo struct {
	gotUser string
	err     error
}

func (s *stubRepo) ListTutorableSkills(context.Context) ([]repositories.SkillRef, error) {
	return []repositories.SkillRef{{ID: 1, Name: "Go", Type: "language"}}, s.err
}

func (s *stubRepo) ListUserPaths(_ context.Context, userID string) ([]repositories.UserPath, error) {
	s.gotUser = userID
	return []repositories.UserPath{{ID: 7, SkillID: 1, SkillName: "Go", SkillType: "language", StartedAt: time.Unix(0, 0).UTC()}}, s.err
}

func serve(repo repositories.Repository, method, path, token string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	learningpaths.RegisterRepository(repo, httpVerifier{})(mux)
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestListEndpoints(t *testing.T) {
	repo := &stubRepo{}
	for _, path := range []string{"/api/v1/learning-paths/skills", "/api/v1/users/me/paths"} {
		rec := serve(repo, http.MethodGet, path, "good")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: want 200, got %d: %s", path, rec.Code, rec.Body)
		}
		var env struct {
			Success bool              `json:"success"`
			Data    []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || !env.Success || len(env.Data) != 1 {
			t.Fatalf("%s: bad envelope %v: %s", path, err, rec.Body)
		}
	}
	if repo.gotUser != httpUser {
		t.Fatalf("paths must use the authenticated user, got %q", repo.gotUser)
	}
}

func TestUnauthenticatedAndWrongMethod(t *testing.T) {
	for _, path := range []string{"/api/v1/learning-paths/skills", "/api/v1/users/me/paths"} {
		if rec := serve(&stubRepo{}, http.MethodGet, path, ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: want 401, got %d", path, rec.Code)
		}
		rec := serve(&stubRepo{}, http.MethodPost, path, "good")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodGet {
			t.Fatalf("%s: want 405 with Allow, got %d %q", path, rec.Code, rec.Header().Get("Allow"))
		}
	}
}

func TestRepositoryErrorIs500WithoutLeak(t *testing.T) {
	rec := serve(&stubRepo{err: errors.New("secret db detail")}, http.MethodGet, "/api/v1/users/me/paths", "good")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
	if body := rec.Body.String(); strings.Contains(body, "secret") {
		t.Fatalf("body leaks cause: %s", body)
	}
}
