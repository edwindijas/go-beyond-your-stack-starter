package skills_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

type listAllItem struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type listAllEnvelope struct {
	Success bool          `json:"success"`
	Data    []listAllItem `json:"data"`
}

// Feature: skills-routes, Property 4: Listing all skills returns every skill ordered by name then id
// **Validates: Requirements 3.3, 3.5**
func TestProperty_ListAllReturnsEverySkillOrderedByNameThenID(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		mux := http.NewServeMux()
		skills.RegisterRoutes(repo)(mux)

		// Small name alphabet so equal names occur under different parents,
		// exercising the id tie-break.
		n := rapid.IntRange(0, 20).Draw(t, "count")
		var expected []listAllItem
		for i := 0; i < n; i++ {
			var parent *int64
			if len(expected) > 0 && rapid.Bool().Draw(t, "hasParent") {
				p := expected[rapid.IntRange(0, len(expected)-1).Draw(t, "parentIdx")].ID
				parent = &p
			}
			name := rapid.SampledFrom([]string{"a", "b", "c", "Go", "go", "x y"}).Draw(t, "name")
			s, err := repo.Create(context.Background(), name, parent)
			if err != nil {
				continue // duplicate sibling name; skip
			}
			expected = append(expected, listAllItem{ID: s.ID, Name: s.Name, ParentID: s.ParentID})
		}
		sort.Slice(expected, func(i, j int) bool {
			if expected[i].Name != expected[j].Name {
				return expected[i].Name < expected[j].Name
			}
			return expected[i].ID < expected[j].ID
		})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/skills?all=true", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}

		var raw struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(expected) == 0 && string(raw.Data) != "[]" {
			t.Fatalf("empty listing data = %s, want []", raw.Data)
		}

		var env listAllEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !env.Success {
			t.Fatalf("success = false")
		}
		if len(env.Data) != len(expected) {
			t.Fatalf("got %d skills, want %d", len(env.Data), len(expected))
		}
		for i, got := range env.Data {
			want := expected[i]
			if got.ID != want.ID || got.Name != want.Name ||
				(got.ParentID == nil) != (want.ParentID == nil) ||
				(got.ParentID != nil && *got.ParentID != *want.ParentID) {
				t.Fatalf("index %d: got %+v, want %+v", i, got, want)
			}
		}
	})
}
