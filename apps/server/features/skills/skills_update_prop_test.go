package skills_test

import (
	"bytes"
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

type updatePropEnvelope struct {
	Data struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	} `json:"data"`
}

func updatePropDo(t *rapid.T, h http.Handler, method, path string, body any) (int, updatePropEnvelope) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var env updatePropEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s %s: invalid JSON %q: %v", method, path, rec.Body.String(), err)
	}
	return rec.Code, env
}

func updatePropCreate(t *rapid.T, h http.Handler, name string, parent *int64) int64 {
	in := map[string]any{"name": name}
	if parent != nil {
		in["parent_id"] = *parent
	}
	code, env := updatePropDo(t, h, http.MethodPost, "/api/skills", in)
	if code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create %q: status %d", name, code)
	}
	return env.Data.ID
}

// Feature: skills-routes, Property 8: Update replaces both name and parent
// **Validates: Requirements 5.1, 5.2**
func TestUpdateReplacesNameAndParent(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mux := http.NewServeMux()
		skills.RegisterRoutes(fakerepo.New())(mux)

		p1 := updatePropCreate(t, mux, "parent-one", nil)
		p2 := updatePropCreate(t, mux, "parent-two", &p1)

		// Previous state of the skill under test: random parent among nil/p1/p2.
		parents := []*int64{nil, &p1, &p2}
		prev := parents[rapid.IntRange(0, 2).Draw(t, "prevParent")]
		id := updatePropCreate(t, mux, "initial", prev)

		// New name is prefixed so it never collides with other skills' names.
		core := rapid.StringMatching(`[a-zA-Z0-9]([a-zA-Z0-9 ]{0,100}[a-zA-Z0-9])?`).Draw(t, "core")
		lead := rapid.StringMatching(`[ \t\n]{0,5}`).Draw(t, "lead")
		trail := rapid.StringMatching(`[ \t\n]{0,5}`).Draw(t, "trail")
		name := lead + "n-" + core + trail

		next := parents[rapid.IntRange(0, 2).Draw(t, "newParent")]
		omit := rapid.Bool().Draw(t, "omitParent")
		in := map[string]any{"name": name}
		switch {
		case next == nil && !omit:
			in["parent_id"] = nil
		case next != nil:
			in["parent_id"] = *next
		}

		path := fmt.Sprintf("/api/skills/%d", id)
		if code, _ := updatePropDo(t, mux, http.MethodPut, path, in); code != http.StatusOK {
			t.Fatalf("update: status %d", code)
		}
		code, got := updatePropDo(t, mux, http.MethodGet, path, nil)
		if code != http.StatusOK {
			t.Fatalf("get: status %d", code)
		}
		if want := strings.TrimSpace(name); got.Data.Name != want {
			t.Fatalf("name = %q, want %q", got.Data.Name, want)
		}
		switch {
		case next == nil && got.Data.ParentID != nil:
			t.Fatalf("parent_id = %d, want null", *got.Data.ParentID)
		case next != nil && (got.Data.ParentID == nil || *got.Data.ParentID != *next):
			t.Fatalf("parent_id = %v, want %d", got.Data.ParentID, *next)
		}
	})
}
