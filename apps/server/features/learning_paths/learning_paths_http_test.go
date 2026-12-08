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
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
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
	repositories.Repository // overview methods are unimplemented and panic if called
	gotUser                 string
	gotSkill                int64
	gotConcepts             []int64
	err                     error
}

func (s *stubRepo) CreatePathWithTasks(_ context.Context, userID string, skillID int64, conceptIDs []int64) (repositories.GeneratedPath, error) {
	s.gotUser, s.gotSkill, s.gotConcepts = userID, skillID, conceptIDs
	return repositories.GeneratedPath{
		UserPath:  repositories.UserPath{ID: 9, SkillID: skillID, SkillName: "Go", SkillType: "language", StartedAt: time.Unix(0, 0).UTC()},
		TaskCount: int64(len(conceptIDs)),
	}, s.err
}

func (s *stubRepo) StartPath(_ context.Context, userID string, skillID int64, conceptIDs []int64) (repositories.StartedPath, error) {
	s.gotUser, s.gotSkill, s.gotConcepts = userID, skillID, conceptIDs
	return repositories.StartedPath{
		GeneratedPath: repositories.GeneratedPath{
			UserPath:  repositories.UserPath{ID: 9, SkillID: skillID, SkillName: "Go", SkillType: "language", StartedAt: time.Unix(0, 0).UTC()},
			TaskCount: int64(len(conceptIDs)),
		},
		Created: true,
	}, s.err
}

func (s *stubRepo) ListPathTasks(context.Context, string, int64) ([]repositories.TaskRow, error) {
	return nil, s.err
}

type stubGap struct {
	ids []int64
	err error
}

func (g stubGap) MissingConceptIDs(context.Context, int64) ([]int64, error) { return g.ids, g.err }

func (g stubGap) Analyze(context.Context, int64) (services.GapAnalysis, error) {
	return services.GapAnalysis{}, g.err
}

func (s *stubRepo) ListTutorableSkills(context.Context) ([]repositories.SkillRef, error) {
	return []repositories.SkillRef{{ID: 1, Name: "Go", Type: "language"}}, s.err
}

func (s *stubRepo) ListUserPaths(_ context.Context, userID string) ([]repositories.UserPath, error) {
	s.gotUser = userID
	return []repositories.UserPath{{ID: 7, SkillID: 1, SkillName: "Go", SkillType: "language", StartedAt: time.Unix(0, 0).UTC()}}, s.err
}

func serve(repo repositories.Repository, method, path, token string) *httptest.ResponseRecorder {
	return serveBody(repo, stubGap{}, method, path, token, "")
}

func serveBody(repo repositories.Repository, gap stubGap, method, path, token, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	learningpaths.RegisterRepository(repo, httpVerifier{}, gap)(mux)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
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
		method, allow := http.MethodPost, http.MethodGet
		if strings.HasSuffix(path, "/paths") {
			method, allow = http.MethodDelete, "GET, POST"
		}
		rec := serve(&stubRepo{}, method, path, "good")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != allow {
			t.Fatalf("%s: want 405 with Allow %q, got %d %q", path, allow, rec.Code, rec.Header().Get("Allow"))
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

func TestGeneratePath(t *testing.T) {
	const path = "/api/v1/users/me/paths"
	repo := &stubRepo{}
	rec := serveBody(repo, stubGap{ids: []int64{3, 1}}, http.MethodPost, path, "good", `{"target_skill_id": 5}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
	var env struct {
		Data struct {
			ID        int64 `json:"id"`
			TaskCount int64 `json:"task_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Data.ID != 9 || env.Data.TaskCount != 2 {
		t.Fatalf("bad body %v: %s", err, rec.Body)
	}
	if repo.gotUser != httpUser || repo.gotSkill != 5 || len(repo.gotConcepts) != 2 || repo.gotConcepts[0] != 3 {
		t.Fatalf("repo got user=%q skill=%d concepts=%v", repo.gotUser, repo.gotSkill, repo.gotConcepts)
	}
}

func TestGeneratePathErrors(t *testing.T) {
	const path = "/api/v1/users/me/paths"
	cases := []struct {
		name string
		gap  stubGap
		body string
		want int
	}{
		{"missing skill", stubGap{}, `{}`, http.StatusUnprocessableEntity},
		{"unknown field", stubGap{}, `{"target_skill_id":1,"x":1}`, http.StatusUnprocessableEntity},
		{"wrong type", stubGap{}, `{"target_skill_id":"a"}`, http.StatusUnprocessableEntity},
		{"bad json", stubGap{}, `{`, http.StatusBadRequest},
		{"skill not found", stubGap{err: services.ErrSkillNotFound}, `{"target_skill_id":1}`, http.StatusNotFound},
		{"no language", stubGap{err: services.ErrTargetNoLanguage}, `{"target_skill_id":1}`, http.StatusUnprocessableEntity},
		{"gap failure", stubGap{err: errors.New("secret db detail")}, `{"target_skill_id":1}`, http.StatusInternalServerError},
	}
	for _, tc := range cases {
		rec := serveBody(&stubRepo{}, tc.gap, http.MethodPost, path, "good", tc.body)
		if rec.Code != tc.want {
			t.Errorf("%s: want %d, got %d: %s", tc.name, tc.want, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: body leaks cause", tc.name)
		}
	}
	if rec := serveBody(&stubRepo{}, stubGap{}, http.MethodPost, path, "", `{"target_skill_id":1}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated: want 401, got %d", rec.Code)
	}
}
