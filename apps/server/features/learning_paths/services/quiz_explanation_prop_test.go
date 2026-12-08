package services

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Feature: task-solving-verification, Property 7: Explanation comes from the chosen option
//
// **Validates: Requirements 5.3**
func TestP7ExplanationComesFromChosenOption(t *testing.T) {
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

		descs := make([]string, n)
		opts := make([]repositories.QuizOption, n)
		for i := range opts {
			// The index suffix keeps every description unique, so a match
			// proves the explanation came from this option's snippet.
			descs[i] = rapid.StringMatching(`[a-z]{3,12}`).Draw(rt, "p7desc") + fmt.Sprintf("#%d", i)
			ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.c%d", i), Language: "go"}
			opts[i] = repositories.QuizOption{ID: fmt.Sprintf("opt-%d", i), Source: ref}
			repo.AddSnippet(ref, repositories.Snippet{
				ConceptName: fmt.Sprintf("C%d", i), Language: "go", Code: "code", Description: descs[i],
			})
		}
		repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{
			{Language: "go", Question: "Which?", CorrectOptionID: opts[correctIdx].ID, Options: opts},
		}})

		v, err := s.SubmitAnswer(ctx, res.Path.ID, *res.NextTaskID, opts[chosenIdx].ID, "")
		if err != nil {
			rt.Fatalf("SubmitAnswer: %v", err)
		}
		if !strings.Contains(v.Explanation, descs[chosenIdx]) {
			rt.Fatalf("explanation %q lacks chosen description %q", v.Explanation, descs[chosenIdx])
		}
		for i, d := range descs {
			if i != chosenIdx && strings.Contains(v.Explanation, d) {
				rt.Fatalf("explanation %q contains description of option %d (%q)", v.Explanation, i, d)
			}
		}
	})
}
