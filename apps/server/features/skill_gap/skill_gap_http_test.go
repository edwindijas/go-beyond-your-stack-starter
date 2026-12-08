package skillgap_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	skillgap "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

const (
	userA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

type verifier struct{}

func (verifier) VerifyAccessToken(token string) (string, error) {
	switch token {
	case "a":
		return userA, nil
	case "b":
		return userB, nil
	}
	return "", errors.New("bad token")
}

func ptr[T any](v T) *T { return &v }

func newRepo() *fakerepo.Repo {
	return &fakerepo.Repo{
		Skills: []fakerepo.Skill{
			{ID: 1, Name: "JavaScript", LanguageSlug: ptr("javascript")},
			{ID: 2, Name: "Python", LanguageSlug: ptr("python")},
			{ID: 3, Name: "Databases"},
		},
		UserSkills: []fakerepo.UserSkill{{UserID: userA, SkillID: 1, Level: repositories.LevelAdvanced}},
		Concepts: []repositories.ConceptRow{
			{ID: 10, Name: "Variables", Description: "Named values.", Level: repositories.LevelBasic, Category: "basics"},
		},
		Mappings: []fakerepo.Mapping{{
			ConceptID: 10, SourceLanguage: "javascript", TargetLanguage: "python", Similarity: 0.9,
			Action: repositories.ActionIgnore, TargetConstruct: ptr("python.variables"),
		}},
	}
}

func serve(repo repositories.Repository, method, target, token string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	skillgap.RegisterRepository(repo, verifier{})(mux)
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

type gapEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		TargetSkill struct {
			ID       int64  `json:"id"`
			Language string `json:"language"`
		} `json:"target_skill"`
		Summary  map[string]int `json:"summary"`
		Concepts []struct {
			ID             int64  `json:"id"`
			LearningStatus string `json:"learning_status"`
		} `json:"concepts"`
	} `json:"data"`
}

const path = "/api/v1/learning-paths/gap-analysis"

func decode(t *testing.T, rec *httptest.ResponseRecorder) gapEnvelope {
	t.Helper()
	var env gapEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("bad body %q: %v", rec.Body, err)
	}
	return env
}

func TestGapAnalysisOK(t *testing.T) {
	rec := serve(newRepo(), http.MethodGet, path+"?target_skill_id=2", "a")
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	env := decode(t, rec)
	if !env.Success || env.Data.TargetSkill.ID != 2 || env.Data.TargetSkill.Language != "python" {
		t.Fatalf("unexpected envelope: %s", rec.Body)
	}
	if len(env.Data.Concepts) != 1 || env.Data.Concepts[0].LearningStatus != "ignore" || env.Data.Summary["total"] != 1 {
		t.Fatalf("unexpected data: %s", rec.Body)
	}
}

func TestGapAnalysisUsesAuthenticatedUser(t *testing.T) {
	repo := newRepo()
	a := decode(t, serve(repo, http.MethodGet, path+"?target_skill_id=2", "a"))
	b := decode(t, serve(repo, http.MethodGet, path+"?target_skill_id=2", "b"))
	if a.Data.Concepts[0].LearningStatus != "ignore" || b.Data.Concepts[0].LearningStatus != "new" {
		t.Fatalf("users must get different results: a=%q b=%q",
			a.Data.Concepts[0].LearningStatus, b.Data.Concepts[0].LearningStatus)
	}
}

func TestGapAnalysisUnauthorized(t *testing.T) {
	for _, token := range []string{"", "nope"} {
		if rec := serve(newRepo(), http.MethodGet, path+"?target_skill_id=2", token); rec.Code != http.StatusUnauthorized {
			t.Fatalf("token %q: want 401, got %d", token, rec.Code)
		}
	}
}

func TestGapAnalysisNotFound(t *testing.T) {
	if rec := serve(newRepo(), http.MethodGet, path+"?target_skill_id=999", "a"); rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d: %s", rec.Code, rec.Body)
	}
}

func TestGapAnalysisMethodNotAllowed(t *testing.T) {
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rec := serve(newRepo(), m, path+"?target_skill_id=2", "a")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodGet {
			t.Fatalf("%s: want 405 with Allow: GET, got %d %q", m, rec.Code, rec.Header().Get("Allow"))
		}
	}
}

func TestGapAnalysisUnprocessable(t *testing.T) {
	cases := map[string]string{
		"missing id":          path,
		"zero":                path + "?target_skill_id=0",
		"negative":            path + "?target_skill_id=-3",
		"not a number":        path + "?target_skill_id=abc",
		"target without slug": path + "?target_skill_id=3",
	}
	for name, target := range cases {
		if rec := serve(newRepo(), http.MethodGet, target, "a"); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: want 422, got %d: %s", name, rec.Code, rec.Body)
		}
	}
}

func TestGapAnalysisInternalErrorHidesCause(t *testing.T) {
	repo := newRepo()
	repo.Err = errors.New("secret db detail")
	rec := serve(repo, http.MethodGet, path+"?target_skill_id=2", "a")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("body leaks cause: %s", rec.Body)
	}
}
