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

type getAfterCreateEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	} `json:"data"`
}

func getAfterCreateDo(t *rapid.T, h http.Handler, method, path string, body []byte) (int, getAfterCreateEnvelope) {
	var rdr *bytes.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var env getAfterCreateEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s %s: invalid JSON response %q: %v", method, path, rec.Body.String(), err)
	}
	return rec.Code, env
}

// Feature: skills-routes, Property 2: Get after create returns an equivalent resource
// **Validates: Requirements 2.1**
func TestGetAfterCreateReturnsEquivalentResource(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mux := http.NewServeMux()
		skills.RegisterRoutes(fakerepo.New())(mux)

		// Optionally create a parent first so parent_id can be non-null.
		var parentID *int64
		if rapid.Bool().Draw(t, "withParent") {
			parentName := rapid.StringMatching(`[a-z]{1,20}`).Draw(t, "parentName")
			body, _ := json.Marshal(map[string]any{"name": parentName})
			code, env := getAfterCreateDo(t, mux, http.MethodPost, "/api/skills", body)
			if code != http.StatusCreated && code != http.StatusOK {
				t.Fatalf("create parent: status %d", code)
			}
			id := env.Data.ID
			parentID = &id
		}

		core := rapid.StringMatching(`[a-zA-Z0-9]([a-zA-Z0-9 ]{0,100}[a-zA-Z0-9])?`).Draw(t, "core")
		lead := rapid.StringMatching(`[ \t\n]{0,5}`).Draw(t, "lead")
		trail := rapid.StringMatching(`[ \t\n]{0,5}`).Draw(t, "trail")
		input := map[string]any{"name": lead + core + trail}
		if parentID != nil {
			input["parent_id"] = *parentID
		}
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}

		code, created := getAfterCreateDo(t, mux, http.MethodPost, "/api/skills", body)
		if code != http.StatusCreated && code != http.StatusOK {
			t.Fatalf("create: status %d", code)
		}

		code, got := getAfterCreateDo(t, mux, http.MethodGet, fmt.Sprintf("/api/skills/%d", created.Data.ID), nil)
		if code != http.StatusOK {
			t.Fatalf("get: status %d", code)
		}
		if got.Data.ID != created.Data.ID {
			t.Fatalf("id = %d, want %d", got.Data.ID, created.Data.ID)
		}
		if want := strings.TrimSpace(lead + core + trail); got.Data.Name != want {
			t.Fatalf("name = %q, want %q", got.Data.Name, want)
		}
		switch {
		case parentID == nil && got.Data.ParentID != nil:
			t.Fatalf("parent_id = %d, want null", *got.Data.ParentID)
		case parentID != nil && (got.Data.ParentID == nil || *got.Data.ParentID != *parentID):
			t.Fatalf("parent_id = %v, want %d", got.Data.ParentID, *parentID)
		}
	})
}
