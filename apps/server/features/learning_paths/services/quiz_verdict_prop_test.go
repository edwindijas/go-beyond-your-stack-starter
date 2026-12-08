package services

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Feature: task-solving-verification, Property 1: Verdict equals comparison with the stored answer
//
// **Validates: Requirements 4.1, 4.9, 5.4**
func TestP1VerdictEqualsStoredAnswerComparison(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(2, 6).Draw(rt, "options")
		correctIdx := rapid.IntRange(0, n-1).Draw(rt, "correct")
		chosenIdx := rapid.IntRange(0, n-1).Draw(rt, "chosen")

		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
		repo.SetSkillLanguage(lpsvcSkillID, "go")
		ctx := lpsvcCtx(t, "u1")
		res := lpsvcMustStart(t, s, ctx)
		if res.NextTaskID == nil {
			rt.Fatal("no task")
		}

		opts := make([]repositories.QuizOption, n)
		for i := range opts {
			ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.c%d", i), Language: "go"}
			opts[i] = repositories.QuizOption{ID: fmt.Sprintf("opt-%d", i), Source: ref}
			repo.AddSnippet(ref, repositories.Snippet{
				ConceptName: fmt.Sprintf("C%d", i), Language: "go", Code: "code", Description: "desc",
			})
		}
		repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{
			{Language: "go", Question: "Which?", CorrectOptionID: opts[correctIdx].ID, Options: opts},
		}})

		v, err := s.SubmitAnswer(ctx, res.Path.ID, *res.NextTaskID, opts[chosenIdx].ID, "")
		if err != nil {
			rt.Fatalf("SubmitAnswer: %v", err)
		}
		if want := chosenIdx == correctIdx; v.Correct != want {
			rt.Fatalf("Correct = %v, want %v (chosen %d, correct %d)", v.Correct, want, chosenIdx, correctIdx)
		}
	})
}
