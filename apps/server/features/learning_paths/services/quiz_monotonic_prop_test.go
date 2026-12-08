package services

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Feature: task-solving-verification, Property 3: Completion is monotonic and keeps its timestamp.
//
// **Validates: Requirements 6.4, 6.6, 6.7**
func TestP3CompletionMonotonicProp(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
		ctx := lpsvcCtx(rt, "u1")

		// The clock moves on every call, so a rewritten completed_at would differ.
		tick := rapid.Int64Range(1, 1_000_000).Draw(rt, "tickSeconds")
		now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		repo.SetClock(func() time.Time {
			now = now.Add(time.Duration(tick) * time.Second)
			return now
		})

		res, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil || res.NextTaskID == nil {
			rt.Fatalf("StartPath = %+v, %v", res, err)
		}
		pathID, taskID := res.Path.ID, *res.NextTaskID

		right := repositories.SnippetRef{ConceptCode: "prog.right", Language: "go"}
		wrong := repositories.SnippetRef{ConceptCode: "prog.wrong", Language: "go"}
		repo.SetSkillLanguage(lpsvcSkillID, "go")
		repo.AddSnippet(right, repositories.Snippet{ConceptName: "Right", Language: "go", Code: "r", Description: "d"})
		repo.AddSnippet(wrong, repositories.Snippet{ConceptName: "Wrong", Language: "go", Code: "w", Description: "d"})
		repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
			Language: "go", Question: "Which?", CorrectOptionID: "a",
			Options: []repositories.QuizOption{{ID: "a", Source: right}, {ID: "b", Source: wrong}},
		}}})

		observe := func() repositories.TaskRow {
			rows, err := repo.ListPathTasks(ctx, "u1", pathID)
			if err != nil {
				rt.Fatalf("ListPathTasks: %v", err)
			}
			for _, r := range rows {
				if r.ID == taskID {
					return r
				}
			}
			rt.Fatalf("task %d vanished", taskID)
			return repositories.TaskRow{}
		}

		// Ids "z" and "" are invalid and must be rejected without effect.
		ids := rapid.SliceOfN(rapid.SampledFrom([]string{"a", "b", "z", ""}), 1, 20).Draw(rt, "submissions")

		prev := observe()
		for i, id := range ids {
			_, _ = s.SubmitAnswer(ctx, pathID, taskID, id, "")
			cur := observe()
			if prev.Completed && !cur.Completed {
				rt.Fatalf("step %d (%q): completed went from true to false", i, id)
			}
			if prev.Completed && (cur.CompletedAt == nil || !cur.CompletedAt.Equal(*prev.CompletedAt)) {
				rt.Fatalf("step %d (%q): completed_at changed from %v to %v", i, id, prev.CompletedAt, cur.CompletedAt)
			}
			if cur.Completed && cur.CompletedAt == nil {
				rt.Fatalf("step %d (%q): completed without completed_at", i, id)
			}
			prev = cur
		}
	})
}
