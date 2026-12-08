package services

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// TestProperty2_IncorrectSubmissionsChangeNothing validates Property 2.
//
// **Validates: Requirements 5.1, 6.2, 6.7, 6.8**
func TestProperty2_IncorrectSubmissionsChangeNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		concepts := lpsvcSolvable(lpsvcDrawConcepts(t))
		repo, _, s := lpsvcFixture(concepts)
		ctx := lpsvcCtx(t, "user-a")

		res, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatalf("StartPath: %v", err)
		}
		rows, err := repo.ListPathTasks(ctx, "user-a", res.Path.ID)
		if err != nil || len(rows) == 0 {
			t.Fatalf("ListPathTasks: %d rows, %v", len(rows), err)
		}
		// Solve a prefix in Task_Order. The target is then the current task,
		// or any completed task when all are done.
		ordered := orderTasks(toTaskRows(rows))
		solved := 0
		for _, r := range ordered {
			if !rapid.Bool().Draw(t, "preSolve") {
				break
			}
			if _, err := lpsvcSolve(t, repo, s, ctx, "user-a", res.Path.ID, r.ID); err != nil {
				t.Fatalf("pre-solve: %v", err)
			}
			solved++
		}
		var target TaskRow
		if solved < len(ordered) {
			target = ordered[solved]
		} else {
			target = rapid.SampledFrom(ordered).Draw(t, "target")
		}

		if target.TaskID == nil {
			t.Fatalf("target task has no definition")
		}

		// Question with 2 to 8 options and one correct id.
		n := rapid.IntRange(2, 8).Draw(t, "options")
		ids := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-z0-9]{1,6}`), n, n, rapid.ID[string]).Draw(t, "ids")
		correct := rapid.IntRange(0, n-1).Draw(t, "correct")
		opts := make([]repositories.QuizOption, n)
		for i, id := range ids {
			ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.p2-%d", i), Language: "go"}
			repo.AddSnippet(ref, repositories.Snippet{
				ConceptName: fmt.Sprintf("Concept%d", i), Language: "go",
				Code: "code", Description: fmt.Sprintf("desc-%d", i),
			})
			opts[i] = repositories.QuizOption{ID: id, Source: ref}
		}
		repo.SetSkillLanguage(lpsvcSkillID, "go")
		repo.SetQuiz(*target.TaskID, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
			Language: "go", Question: "Which?", CorrectOptionID: ids[correct], Options: opts,
		}}})

		before := lpsvcTake(t, repo, "user-a")

		for range rapid.IntRange(1, 3).Draw(t, "submissions") {
			wrong := rapid.SampledFrom(p2Without(ids, correct)).Draw(t, "wrong")
			v, err := s.SubmitAnswer(ctx, res.Path.ID, target.ID, wrong, "")
			if err != nil {
				t.Fatalf("SubmitAnswer(%q): %v", wrong, err)
			}
			if v.Correct || v.Task != nil || strings.TrimSpace(v.Explanation) == "" {
				t.Fatalf("verdict = %+v, want incorrect with explanation and no task", v)
			}
			if after := lpsvcTake(t, repo, "user-a"); !reflect.DeepEqual(before, after) {
				t.Fatalf("state changed by incorrect submission:\nbefore %+v\nafter  %+v", before, after)
			}
		}
	})
}

// p2Without returns ids without the element at index skip.
func p2Without(ids []string, skip int) []string {
	out := make([]string, 0, len(ids)-1)
	for i, id := range ids {
		if i != skip {
			out = append(out, id)
		}
	}
	return out
}
