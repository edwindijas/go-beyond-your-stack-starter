package userskills_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	userskills "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

const testUser = "11111111-1111-1111-1111-111111111111"

type verifier struct{}

func (verifier) VerifyAccessToken(token string) (string, error) {
	if token == "good" {
		return testUser, nil
	}
	return "", errors.New("bad token")
}

func newMux(repo repositories.Repository) *http.ServeMux {
	mux := http.NewServeMux()
	userskills.RegisterRepository(repo, verifier{})(mux)
	return mux
}

func do(mux *http.ServeMux, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestSmoke_CRUD(t *testing.T) {
	repo := fakerepo.New()
	repo.RegisterSkill(7, "Go")
	mux := newMux(repo)
	const base = "/api/v1/users/me/skills"

	rec := do(mux, http.MethodPost, base, `{"skill_id":7,"proficiency_level":"beginner","years_of_experience":1.5}`, "good")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var env struct {
		Data struct {
			ID     string `json:"id"`
			UserID string `json:"user_id"`
			Skill  struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"skill"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.UserID != testUser || env.Data.Skill.Name != "Go" || env.Data.ID == "" {
		t.Fatalf("unexpected body: %s", rec.Body)
	}
	item := base + "/" + env.Data.ID

	if rec := do(mux, http.MethodGet, base, "", "good"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Go"`) {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, http.MethodPut, item, `{"proficiency_level":"expert","years_of_experience":null}`, "good"); rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	rec = do(mux, http.MethodDelete, item, "", "good")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":null`) {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, http.MethodGet, item, "", "good"); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "User skill not found") {
		t.Fatalf("get after delete: %d %s", rec.Code, rec.Body)
	}
}

func TestSmoke_Errors(t *testing.T) {
	repo := fakerepo.New()
	repo.RegisterSkill(7, "Go")
	mux := newMux(repo)
	const base = "/api/v1/users/me/skills"
	good := `{"skill_id":7,"proficiency_level":"beginner"}`

	cases := []struct {
		name, method, path, body, token string
		want                            int
	}{
		{"no token", http.MethodGet, base, "", "", http.StatusUnauthorized},
		{"unknown field", http.MethodPost, base, `{"skill_id":7,"proficiency_level":"beginner","user_id":"x"}`, "good", http.StatusBadRequest},
		{"malformed", http.MethodPost, base, `{`, "good", http.StatusBadRequest},
		{"invalid level", http.MethodPost, base, `{"skill_id":7,"proficiency_level":"god"}`, "good", http.StatusUnprocessableEntity},
		{"unknown skill", http.MethodPost, base, `{"skill_id":8,"proficiency_level":"beginner"}`, "good", http.StatusNotFound},
		{"too large", http.MethodPost, base, `{"proficiency_level":"` + strings.Repeat("a", 1<<20) + `"}`, "good", http.StatusRequestEntityTooLarge},
		{"bad id", http.MethodGet, base + "/nope", "", "good", http.StatusUnprocessableEntity},
		{"405", http.MethodPatch, base, "", "good", http.StatusMethodNotAllowed},
	}
	for _, c := range cases {
		if rec := do(mux, c.method, c.path, c.body, c.token); rec.Code != c.want {
			t.Errorf("%s: got %d want %d (%s)", c.name, rec.Code, c.want, rec.Body)
		}
	}
	if rec := do(mux, http.MethodPatch, base, "", "good"); rec.Header().Get("Allow") != "GET, POST" {
		t.Errorf("Allow = %q", rec.Header().Get("Allow"))
	}

	if rec := do(mux, http.MethodPost, base, good, "good"); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d", rec.Code)
	}
	if rec := do(mux, http.MethodPost, base, good, "good"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Skill already added") {
		t.Errorf("duplicate: %d %s", rec.Code, rec.Body)
	}

	repo.SetError(errors.New("boom secret"))
	rec := do(mux, http.MethodGet, base, "", "good")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("500: %d %s", rec.Code, rec.Body)
	}
}
