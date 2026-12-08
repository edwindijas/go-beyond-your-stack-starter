package learningpaths_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Feature: task-workspace-redesign, Property 12: Invalid submissions are rejected and not stored
//
// Validates: Requirements 12.4, 12.5, 12.6, 12.7
func TestProp_InvalidSubmissionsRejectedAndNotStored(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		mux, repo := ovServerRepo()
		repo.SetSkillLanguage(1, "go")
		tid := int64(10 * 100)
		title, typ, diff := "task", "code-writing", "basic"
		mins := int32(10)
		repo.SetConceptTasks(10, repositories.TaskRow{
			ConceptName: "concept 10", ConceptLevel: "basic", ConceptCategory: "core",
			TaskID: &tid, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff, EstimatedMinutes: &mins,
			Languages: []string{"go", "python"},
		})
		started, _ := ovStartPath(t, mux, ovOwner)
		pathID, taskID := started.Data.ID, *started.Data.NextTaskID
		task := fmt.Sprintf("%s/%d/tasks/%d", ovBase, pathID, taskID)

		marshal := func(m map[string]any) string {
			b, err := json.Marshal(m)
			if err != nil {
				rt.Fatalf("marshal: %v", err)
			}
			return string(b)
		}
		validCode := rapid.StringMatching(`[a-z]{1,30}`).Draw(rt, "validCode")
		validLang := rapid.SampledFrom([]string{"go", "python"}).Draw(rt, "validLang")

		var body string
		switch rapid.IntRange(0, 3).Draw(rt, "kind") {
		case 0: // extra field next to an otherwise valid body
			key := rapid.OneOf(
				rapid.SampledFrom([]string{"completed", "status", "user_id"}),
				rapid.StringMatching(`[a-z_]{1,12}`).Filter(func(s string) bool { return s != "language" && s != "code" }),
			).Draw(rt, "extraKey")
			val := rapid.SampledFrom([]any{true, false, "completed", "pending", 1, 0}).Draw(rt, "extraVal")
			body = marshal(map[string]any{"language": validLang, "code": validCode, key: val})
		case 1: // language outside answer.languages
			lang := rapid.String().Filter(func(s string) bool { return s != "go" && s != "python" }).Draw(rt, "badLang")
			body = marshal(map[string]any{"language": lang, "code": validCode})
		case 2: // empty or whitespace-only code
			code := rapid.StringMatching(`[ \t\r\n]{0,40}`).Draw(rt, "blank")
			body = marshal(map[string]any{"language": validLang, "code": code})
		default: // code longer than 20000 characters
			extra := rapid.IntRange(1, 50).Draw(rt, "extra")
			body = marshal(map[string]any{"language": validLang, "code": strings.Repeat("a", 20000+extra)})
		}

		rec := ovDo(mux, http.MethodPost, task+"/submissions", ovOwner, body)
		if rec.Code != http.StatusUnprocessableEntity {
			rt.Fatalf("want 422, got %d: %.200s (body %.200s)", rec.Code, rec.Body, body)
		}
		if env := ovEnv(t, rec); *env.Success {
			rt.Fatalf("want failure envelope: %.200s", rec.Body)
		}

		// Nothing is stored and the task is untouched.
		if _, ok, err := repo.LatestSubmission(context.Background(), ovOwner, pathID, taskID); err != nil || ok {
			rt.Fatalf("a submission was stored (ok=%v, err=%v)", ok, err)
		}
		if got := ovDo(mux, http.MethodGet, task+"/submissions/latest", ovOwner, ""); got.Code != http.StatusNotFound {
			rt.Fatalf("latest: want 404, got %d: %.200s", got.Code, got.Body)
		}
		rows, err := repo.ListPathTasks(context.Background(), ovOwner, pathID)
		if err != nil {
			rt.Fatalf("list tasks: %v", err)
		}
		for _, r := range rows {
			if r.Completed {
				rt.Fatalf("task completed by an invalid submission: %+v", r)
			}
		}
	}) // rapid runs 100 checks by default
}
