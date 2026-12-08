package learningpaths_test

import (
	"fmt"
	"net/http"
	"testing"

	"pgregory.net/rapid"
)

// Feature: task-workspace-redesign, Property 2: Foreign and missing tasks are indistinguishable
//
// **Validates: Requirements 1.7**
func TestProp_ForeignAndMissingTasksAreIndistinguishable(t *testing.T) {
	endpoints := []struct {
		name, method, suffix, body string
	}{
		{"overview", http.MethodGet, "/overview", ""},
		{"question", http.MethodGet, "/question", ""},
		{"answer", http.MethodPost, "/answer", `{"option_id":"a"}`},
		{"submit", http.MethodPost, "/submissions", `{"language":"go","code":"package main"}`},
		{"latest", http.MethodGet, "/submissions/latest", ""},
	}
	rapid.Check(t, func(rt *rapid.T) {
		owner := rapid.StringMatching(`owner-[a-z0-9]{1,8}`).Draw(rt, "owner")
		other := rapid.StringMatching(`other-[a-z0-9]{1,8}`).Draw(rt, "other")
		mux, _ := ovServerRepo()
		own, code := ovStartPath(t, mux, owner)
		if code != http.StatusCreated || own.Data.NextTaskID == nil {
			rt.Fatalf("owner start: %d %+v", code, own.Data)
		}
		foreign, code := ovStartPath(t, mux, other)
		if code != http.StatusCreated || foreign.Data.NextTaskID == nil {
			rt.Fatalf("other start: %d %+v", code, foreign.Data)
		}

		// Ids far above anything the fake repository hands out.
		missingTask := rapid.Int64Range(100000, 1<<40).Draw(rt, "missingTask")
		missingPath := rapid.Int64Range(100000, 1<<40).Draw(rt, "missingPath")

		urls := map[string]string{
			// Missing task in the caller's own path.
			"missing task": fmt.Sprintf("%s/%d/tasks/%d", ovBase, own.Data.ID, missingTask),
			// Another user's task id under the caller's own path.
			"task of other user": fmt.Sprintf("%s/%d/tasks/%d", ovBase, own.Data.ID, *foreign.Data.NextTaskID),
			// Another user's path with that user's real task.
			"path of other user": fmt.Sprintf("%s/%d/tasks/%d", ovBase, foreign.Data.ID, *foreign.Data.NextTaskID),
			// The caller's own task id under another user's path.
			"own task in other path": fmt.Sprintf("%s/%d/tasks/%d", ovBase, foreign.Data.ID, *own.Data.NextTaskID),
			// Missing path.
			"missing path": fmt.Sprintf("%s/%d/tasks/%d", ovBase, missingPath, missingTask),
		}

		for _, ep := range endpoints {
			var wantBody string
			for _, name := range []string{"missing task", "task of other user", "path of other user", "own task in other path", "missing path"} {
				rec := ovDo(mux, ep.method, urls[name]+ep.suffix, owner, ep.body)
				if rec.Code != http.StatusNotFound {
					rt.Fatalf("%s/%s: want 404, got %d: %s", ep.name, name, rec.Code, rec.Body)
				}
				if wantBody == "" {
					wantBody = rec.Body.String()
					continue
				}
				if got := rec.Body.String(); got != wantBody {
					rt.Fatalf("%s/%s: body differs:\n got %s\nwant %s", ep.name, name, got, wantBody)
				}
			}
		}
	}) // rapid runs 100 checks by default
}
