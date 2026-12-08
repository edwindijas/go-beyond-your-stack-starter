package services

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

type p10Option struct {
	id   string
	code string
}

// p10Options draws options with distinct ids and arbitrary code, in stored order.
func p10Options() *rapid.Generator[[]p10Option] {
	return rapid.Custom(func(t *rapid.T) []p10Option {
		n := rapid.IntRange(1, 8).Draw(t, "n")
		ids := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-z0-9]{1,6}`), n, n, rapid.ID[string]).Draw(t, "ids")
		out := make([]p10Option, n)
		for i, id := range ids {
			out[i] = p10Option{id: id, code: rapid.String().Draw(t, "code")}
		}
		return out
	})
}

// Feature: task-solving-verification, Property 10: Question options carry id and code
//
// **Validates: Requirements 3.1**
func TestProp_QuestionOptionsCarryIDAndCode(tt *testing.T) {
	rapid.Check(tt, func(t *rapid.T) {
		opts := p10Options().Draw(t, "options")

		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
		repo.SetSkillLanguage(lpsvcSkillID, "go")
		ctx := lpsvcCtx(t, "u1")
		res := lpsvcMustStart(tt, s, ctx)
		if res.NextTaskID == nil {
			t.Fatal("no task")
		}

		stored := make([]repositories.QuizOption, len(opts))
		for i, o := range opts {
			ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.c%d", i), Language: "go"}
			stored[i] = repositories.QuizOption{ID: o.id, Source: ref}
			repo.AddSnippet(ref, repositories.Snippet{
				ConceptName: fmt.Sprintf("name-%d", i), Language: "go", Code: o.code, Description: fmt.Sprintf("desc-%d", i),
			})
		}
		repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{
			{Language: "go", Question: "Which?", CorrectOptionID: opts[0].id, Options: stored},
		}})

		q, err := s.GetQuestion(ctx, res.Path.ID, *res.NextTaskID, "")
		if err != nil {
			t.Fatalf("GetQuestion: %v", err)
		}
		if len(q.Options) != len(opts) {
			t.Fatalf("got %d options, want %d", len(q.Options), len(opts))
		}
		for i, o := range opts {
			if want := (QuestionOption{ID: o.id, Code: o.code}); q.Options[i] != want {
				t.Fatalf("option %d = %+v, want %+v", i, q.Options[i], want)
			}
		}
	})
}
