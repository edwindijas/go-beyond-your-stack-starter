package learningpaths_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	learningpaths "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Feature: task-workspace-redesign, Property 14: Completed tasks refuse submissions
//
// **Validates: Requirements 12.12**
func TestProp_CompletedTasksRefuseSubmissions(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 5).Draw(rt, "tasks")
		done := rapid.IntRange(1, n).Draw(rt, "completed")
		languages := []string{"go", "python", "rust"}

		repo := fakerepo.New()
		repo.AddSkill(repositories.SkillRef{ID: 1, Name: "Go", Type: "language"})
		repo.SetSkillLanguage(1, "go")
		ids := make([]int64, n)
		for i := 0; i < n; i++ {
			cid := int64(10 + i)
			ids[i] = cid
			tid := cid * 100
			title, typ, diff := fmt.Sprintf("task %d", i), "code-writing", "basic"
			mins := int32(10)
			repo.SetConceptTasks(cid, repositories.TaskRow{
				ConceptName: fmt.Sprintf("concept %d", cid), ConceptLevel: "basic", ConceptCategory: "core",
				TaskID: &tid, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff, EstimatedMinutes: &mins,
				Languages: languages,
			})
		}
		mux := http.NewServeMux()
		learningpaths.RegisterRepository(repo, ovVerifier{}, lockedGapSource{ids: ids})(mux)

		started, _ := ovStartPath(t, mux, ovOwner)
		pathID := started.Data.ID
		ctx := context.Background()
		rows, err := repo.ListPathTasks(ctx, ovOwner, pathID)
		if err != nil || len(rows) != n {
			rt.Fatalf("list tasks: %v (%d rows)", err, len(rows))
		}

		// Every task gets one stored submission while it is still open, then
		// the first `done` tasks are completed in order.
		for _, r := range rows[:done] {
			if _, err := repo.CreateSubmission(ctx, ovOwner, pathID, r.ID, r.ConceptID, "go", "seed"); err != nil {
				rt.Fatalf("seed submission: %v", err)
			}
		}
		for _, r := range rows[:done] {
			if err := repo.CompleteTask(ctx, ovOwner, pathID, r.ID); err != nil {
				rt.Fatalf("complete: %v", err)
			}
		}

		target := rows[rapid.IntRange(0, done-1).Draw(rt, "target")]
		lang := rapid.SampledFrom(languages).Draw(rt, "language")
		code := rapid.StringMatching(`[a-z][a-z0-9 ]{0,40}`).Draw(rt, "code")
		body := fmt.Sprintf(`{"language":%q,"code":%q}`, lang, code)

		snapshot := func() (any, []any) {
			tasks, err := repo.ListPathTasks(ctx, ovOwner, pathID)
			if err != nil {
				rt.Fatalf("list tasks: %v", err)
			}
			var subs []any
			for _, r := range rows[:done] {
				s, ok, err := repo.LatestSubmission(ctx, ovOwner, pathID, r.ID)
				if err != nil {
					rt.Fatalf("latest: %v", err)
				}
				subs = append(subs, [2]any{s, ok})
			}
			return tasks, subs
		}
		beforeTasks, beforeSubs := snapshot()

		rec := ovDo(mux, http.MethodPost, fmt.Sprintf("%s/%d/tasks/%d/submissions", ovBase, pathID, target.ID), ovOwner, body)
		if rec.Code != http.StatusConflict {
			rt.Fatalf("want 409, got %d: %s", rec.Code, rec.Body)
		}
		if env := ovEnv(t, rec); *env.Success {
			rt.Fatalf("want failure envelope: %s", rec.Body)
		}

		afterTasks, afterSubs := snapshot()
		if !reflect.DeepEqual(beforeTasks, afterTasks) {
			rt.Fatalf("tasks changed:\nbefore %+v\nafter  %+v", beforeTasks, afterTasks)
		}
		if !reflect.DeepEqual(beforeSubs, afterSubs) {
			rt.Fatalf("submissions changed:\nbefore %+v\nafter  %+v", beforeSubs, afterSubs)
		}
	}) // rapid runs 100 checks by default
}
