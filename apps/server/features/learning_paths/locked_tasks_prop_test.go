package learningpaths_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"

	learningpaths "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
)

// lockedGapSource reports the generated concepts as the path's gap.
type lockedGapSource struct{ ids []int64 }

func (g lockedGapSource) MissingConceptIDs(_ context.Context, _ int64) ([]int64, error) {
	return g.ids, nil
}

func (g lockedGapSource) Analyze(_ context.Context, _ int64) (services.GapAnalysis, error) {
	out := services.GapAnalysis{TargetSkill: services.GapSkill{ID: 1, Name: "Go", Type: "language", Language: "go"}}
	for _, id := range g.ids {
		out.Concepts = append(out.Concepts, services.GapConcept{
			ID: id, Name: fmt.Sprintf("concept %d", id), Level: "basic", Category: "core",
			LearningStatus: "new", Explanation: "x",
		})
	}
	return out, nil
}

// lockedMarkers are the unique strings of one task that must never reach a
// locked-task response.
func lockedMarkers(i int, salt string) (title, question, outcome, hint, code string) {
	return fmt.Sprintf("QTITLE%d%s", i, salt), fmt.Sprintf("QQUEST%d%s", i, salt),
		fmt.Sprintf("QOUTCOME%d%s", i, salt), fmt.Sprintf("QHINT%d%s", i, salt),
		fmt.Sprintf("QCODE%d%s", i, salt)
}

// Feature: task-workspace-redesign, Property 4: Locked tasks are refused without leaking or changing anything
//
// **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 14.3**
func TestProp_LockedTasksRefusedWithoutLeakOrChange(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(2, 6).Draw(rt, "tasks")
		done := rapid.IntRange(0, n-2).Draw(rt, "completed") // leaves at least one locked task
		salt := rapid.StringMatching(`[a-z0-9]{6}`).Draw(rt, "salt")

		repo := fakerepo.New()
		repo.AddSkill(repositories.SkillRef{ID: 1, Name: "Go", Type: "language"})
		repo.SetSkillLanguage(1, "go")
		ids := make([]int64, n)
		for i := 0; i < n; i++ {
			cid := int64(10 + i)
			ids[i] = cid
			tid := cid * 100
			title, question, outcome, hint, code := lockedMarkers(i, salt)
			typ := rapid.SampledFrom([]string{"code_writing", "exercise", "quiz"}).Draw(rt, "type")
			diff, mins := "basic", int32(10)
			desc := "desc " + title
			repo.SetConceptTasks(cid, repositories.TaskRow{
				ConceptName: fmt.Sprintf("concept %d", cid), ConceptLevel: "basic", ConceptCategory: "core",
				TaskID: &tid, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff, EstimatedMinutes: &mins,
				TaskDescription: &desc, TaskQuestion: &question, ExpectedOutcome: &outcome,
				TaskHints: []string{hint}, Languages: []string{"go"}, HasChoiceQuestion: true,
			})
			ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.c%d", i), Language: "go"}
			repo.AddSnippet(ref, repositories.Snippet{
				ConceptName: fmt.Sprintf("C%d", i), Language: "go", Code: code, Description: "d " + code,
			})
			opts := []repositories.QuizOption{{ID: "a", Source: ref}, {ID: "b", Source: ref}}
			repo.SetQuiz(tid, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
				Language: "go", Question: question, CorrectOptionID: "b", Options: opts,
			}}})
		}
		mux := http.NewServeMux()
		learningpaths.RegisterRepository(repo, ovVerifier{}, lockedGapSource{ids: ids})(mux)

		started, _ := ovStartPath(t, mux, ovOwner)
		pathID := started.Data.ID
		rows, err := repo.ListPathTasks(context.Background(), ovOwner, pathID)
		if err != nil || len(rows) != n {
			rt.Fatalf("list tasks: %v (%d rows)", err, len(rows))
		}
		for _, r := range rows[:done] {
			if err := repo.CompleteTask(context.Background(), ovOwner, pathID, r.ID); err != nil {
				rt.Fatalf("complete: %v", err)
			}
		}
		currentID := rows[done].ID

		lockedIdx := rapid.IntRange(done+1, n-1).Draw(rt, "locked")
		title, question, outcome, hint, code := lockedMarkers(lockedIdx, salt)
		markers := []string{title, question, outcome, hint, code}
		task := fmt.Sprintf("%s/%d/tasks/%d", ovBase, pathID, rows[lockedIdx].ID)

		snapshot := func() (any, []any) {
			tasks, err := repo.ListPathTasks(context.Background(), ovOwner, pathID)
			if err != nil {
				rt.Fatalf("list tasks: %v", err)
			}
			var subs []any
			for _, r := range rows {
				s, ok, err := repo.LatestSubmission(context.Background(), ovOwner, pathID, r.ID)
				if err != nil {
					rt.Fatalf("latest: %v", err)
				}
				subs = append(subs, [2]any{s, ok})
			}
			return tasks, subs
		}
		beforeTasks, beforeSubs := snapshot()

		lang := rapid.SampledFrom([]string{"", "?language=go"}).Draw(rt, "language")
		subBody := fmt.Sprintf(`{"language":"go","code":%q}`, rapid.StringMatching(`[a-z ]{1,20}`).Draw(rt, "code"))
		ansBody := fmt.Sprintf(`{"option_id":%q}`, rapid.SampledFrom([]string{"a", "b"}).Draw(rt, "option"))
		for _, c := range []struct{ name, method, path, body string }{
			{"overview", http.MethodGet, task + "/overview", ""},
			{"question", http.MethodGet, task + "/question" + lang, ""},
			{"answer", http.MethodPost, task + "/answer", ansBody},
			{"submission", http.MethodPost, task + "/submissions", subBody},
			{"latest", http.MethodGet, task + "/submissions/latest", ""},
		} {
			rec := ovDo(mux, c.method, c.path, ovOwner, c.body)
			if rec.Code != http.StatusForbidden {
				rt.Fatalf("%s: want 403, got %d: %s", c.name, rec.Code, rec.Body)
			}
			env := ovEnv(t, rec)
			if *env.Success || *env.Message != "Complete your current task first" {
				rt.Fatalf("%s: bad envelope: %s", c.name, rec.Body)
			}
			var data struct {
				CurrentTaskID int64 `json:"current_task_id"`
			}
			if err := json.Unmarshal(env.Data, &data); err != nil || data.CurrentTaskID != currentID {
				rt.Fatalf("%s: want current_task_id %d, got %s", c.name, currentID, rec.Body)
			}
			for _, m := range markers {
				if strings.Contains(rec.Body.String(), m) {
					rt.Fatalf("%s: body leaks %q: %s", c.name, m, rec.Body)
				}
			}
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
