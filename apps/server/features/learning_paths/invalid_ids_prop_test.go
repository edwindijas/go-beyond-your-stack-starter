package learningpaths_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// invalidIDSegment draws a URL path segment that is not a positive integer.
// Segments contain no '/', '?', '#' or '%', so they stay one path segment.
func invalidIDSegment() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.Just("0"),
		rapid.Map(rapid.IntRange(0, 5), func(n int) string { return strings.Repeat("0", n+1) }),
		rapid.Map(rapid.Int64Range(1, 1<<62), func(n int64) string { return fmt.Sprintf("-%d", n) }),
		rapid.StringMatching(`[a-zA-Z_.~-]{1,10}`).Filter(func(s string) bool { return !strings.HasPrefix(s, "-") || len(s) > 1 }),
		rapid.StringMatching(`[0-9]{1,5}[a-z.]{1,3}[0-9]{0,3}`),
		// Larger than int64.
		rapid.StringMatching(`[1-9][0-9]{19,30}`),
		rapid.Just("9223372036854775808"),
		rapid.Just("1e3"),
		rapid.Just("0x10"),
		rapid.Just("-"),
	)
}

// Feature: task-workspace-redesign, Property 3: Invalid ids are rejected
//
// **Validates: Requirements 1.8**
func TestProp_InvalidIDsAreRejected(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		f := p9Setup(t, []string{"a", "b"}, 1)
		rows := f.tasks(rt)
		if len(rows) == 0 {
			rt.Fatalf("fixture has no tasks")
		}
		validPath := fmt.Sprintf("%d", f.pathID)
		validTask := fmt.Sprintf("%d", rows[0].ID)

		// At least one of the two ids is invalid.
		pathID, taskID := validPath, validTask
		switch rapid.IntRange(0, 2).Draw(rt, "which") {
		case 0:
			pathID = invalidIDSegment().Draw(rt, "pathId")
		case 1:
			taskID = invalidIDSegment().Draw(rt, "taskId")
		default:
			pathID = invalidIDSegment().Draw(rt, "pathId")
			taskID = invalidIDSegment().Draw(rt, "taskId")
		}
		base := fmt.Sprintf("%s/%s/tasks/%s", ovBase, pathID, taskID)

		endpoints := []struct{ name, method, path, body string }{
			{"overview", http.MethodGet, base + "/overview", ""},
			{"question", http.MethodGet, base + "/question", ""},
			{"answer", http.MethodPost, base + "/answer", `{"option_id":"b"}`},
			{"submission", http.MethodPost, base + "/submissions", `{"language":"go","code":"package main"}`},
			{"latest", http.MethodGet, base + "/submissions/latest", ""},
		}
		before := f.tasks(rt)
		for _, e := range endpoints {
			rec := ovDo(f.mux, e.method, e.path, ovOwner, e.body)
			if rec.Code != http.StatusUnprocessableEntity {
				rt.Fatalf("%s %s: want 422, got %d: %s", e.name, e.path, rec.Code, rec.Body)
			}
			if env := ovEnv(t, rec); *env.Success {
				rt.Fatalf("%s %s: want failure envelope: %s", e.name, e.path, rec.Body)
			}
		}
		if after := f.tasks(rt); !reflect.DeepEqual(before, after) {
			rt.Fatalf("ids %q/%q changed tasks:\nbefore %+v\nafter  %+v", pathID, taskID, before, after)
		}
	}) // rapid runs 100 checks by default
}
