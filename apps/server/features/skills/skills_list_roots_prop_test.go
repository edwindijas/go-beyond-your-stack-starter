package skills_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

type listRootsResource struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type listRootsEnvelope struct {
	Success bool                `json:"success"`
	Data    []listRootsResource `json:"data"`
}

// listRootsDo sends a request to the handler and returns the recorder.
func listRootsDo(h http.Handler, method, target string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Feature: skills-routes, Property 3: Listing roots returns exactly the created root skills
// **Validates: Requirements 3.1, 3.2, 3.4**
func TestProperty3_ListingRootsReturnsExactlyCreatedRoots(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mux := http.NewServeMux()
		skills.RegisterRoutes(fakerepo.New())(mux)

		n := rapid.IntRange(0, 15).Draw(t, "count")
		wantRoots := map[int64]string{}
		var createdIDs []int64

		for i := 0; i < n; i++ {
			// Unique names avoid sibling-name conflicts.
			suffix := rapid.StringMatching(`[a-z0-9]{0,8}`).Draw(t, "suffix")
			name := fmt.Sprintf("skill-%d-%s", i, suffix)

			input := map[string]any{"name": name}
			asChild := len(createdIDs) > 0 && rapid.Bool().Draw(t, "asChild")
			if asChild {
				input["parent_id"] = rapid.SampledFrom(createdIDs).Draw(t, "parent")
			} else if rapid.Bool().Draw(t, "explicitNull") {
				input["parent_id"] = nil
			}

			body, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			rec := listRootsDo(mux, http.MethodPost, "/api/skills", body)
			if rec.Code != http.StatusCreated {
				t.Fatalf("create %s: status %d body %s", body, rec.Code, rec.Body.String())
			}
			var env struct {
				Data listRootsResource `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			createdIDs = append(createdIDs, env.Data.ID)
			if !asChild {
				wantRoots[env.Data.ID] = name
			}
		}

		for _, target := range []string{"/api/skills", "/api/skills?all=false"} {
			rec := listRootsDo(mux, http.MethodGet, target, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d", target, rec.Code)
			}
			if len(wantRoots) == 0 && !bytes.Contains(rec.Body.Bytes(), []byte(`"data":[]`)) {
				t.Fatalf("GET %s: want empty array data, got %s", target, rec.Body.String())
			}
			var env listRootsEnvelope
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if !env.Success {
				t.Fatalf("GET %s: success false", target)
			}
			if len(env.Data) != len(wantRoots) {
				t.Fatalf("GET %s: got %d skills, want %d", target, len(env.Data), len(wantRoots))
			}
			var gotIDs, wantIDs []int64
			for _, s := range env.Data {
				if s.ParentID != nil {
					t.Fatalf("GET %s: non-root skill %d returned", target, s.ID)
				}
				if wantRoots[s.ID] != s.Name {
					t.Fatalf("GET %s: unexpected skill %d %q", target, s.ID, s.Name)
				}
				gotIDs = append(gotIDs, s.ID)
			}
			for id := range wantRoots {
				wantIDs = append(wantIDs, id)
			}
			sort.Slice(gotIDs, func(i, j int) bool { return gotIDs[i] < gotIDs[j] })
			sort.Slice(wantIDs, func(i, j int) bool { return wantIDs[i] < wantIDs[j] })
			for i := range gotIDs {
				if gotIDs[i] != wantIDs[i] {
					t.Fatalf("GET %s: ids %v, want %v", target, gotIDs, wantIDs)
				}
			}
		}
	})
}
