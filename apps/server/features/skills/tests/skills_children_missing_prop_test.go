package skills_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

func childrenMissingNewMux() *http.ServeMux {
	mux := http.NewServeMux()
	skills.RegisterRoutes(fakerepo.New())(mux)
	return mux
}

func childrenMissingDo(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// Feature: skills-routes, Property 7: Children of a non-existent skill yield 404
// **Validates: Requirements 4.3**
func TestPropertyChildrenOfMissingSkillYield404(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mux := childrenMissingNewMux()

		// Optionally create some skills so the store is not empty.
		n := rapid.IntRange(0, 5).Draw(t, "existing")
		existing := map[int64]bool{}
		for i := 0; i < n; i++ {
			rec := childrenMissingDo(mux, http.MethodPost, "/api/skills", fmt.Sprintf(`{"name":"s%d"}`, i))
			if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
				t.Fatalf("create: status %d body %s", rec.Code, rec.Body.String())
			}
			var env struct {
				Data struct {
					ID int64 `json:"id"`
				} `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Data.ID < 1 {
				t.Fatalf("decode create: %v body %s", err, rec.Body.String())
			}
			existing[env.Data.ID] = true
		}

		var id int64
		if rapid.Bool().Draw(t, "deleted") {
			// Create then delete a skill, and use its id.
			rec := childrenMissingDo(mux, http.MethodPost, "/api/skills", `{"name":"victim"}`)
			var env struct {
				Data struct {
					ID int64 `json:"id"`
				} `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Data.ID < 1 {
				t.Fatalf("decode create: %v body %s", err, rec.Body.String())
			}
			id = env.Data.ID
			if del := childrenMissingDo(mux, http.MethodDelete, fmt.Sprintf("/api/skills/%d", id), ""); del.Code != http.StatusOK {
				t.Fatalf("delete: status %d body %s", del.Code, del.Body.String())
			}
		} else {
			id = rapid.Int64Range(1, 1<<62).Draw(t, "id")
			for existing[id] {
				id++
			}
		}

		rec := childrenMissingDo(mux, http.MethodGet, fmt.Sprintf("/api/skills/%d/children", id), "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("id %d: want 404, got %d body %s", id, rec.Code, rec.Body.String())
		}
	})
}
