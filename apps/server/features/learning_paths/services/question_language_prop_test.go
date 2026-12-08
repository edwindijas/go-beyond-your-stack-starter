package services

import (
	"errors"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

var p16Pool = []string{"go", "python", "java", "rust", "typescript", "ruby", "c", "kotlin"}

// Feature: task-workspace-redesign, Property 16: Question language parameter
//
// **Validates: Requirements 16.7, 16.8**
func TestProp_QuestionLanguageParameter(tt *testing.T) {
	rapid.Check(tt, func(t *rapid.T) {
		langs := rapid.SliceOfNDistinct(rapid.SampledFrom(p16Pool), 1, 5, rapid.ID[string]).Draw(t, "answerLanguages")

		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
		id, title, typ, diff := int64(10*100), "task", "exercise", levelBasic
		repo.SetConceptTasks(10, repositories.TaskRow{
			ConceptName: "concept", ConceptLevel: levelBasic, ConceptCategory: "core",
			TaskID: &id, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff,
			Languages: langs,
		})

		// One question per pool language, each with a distinct text, so the
		// stored question of a language is identifiable.
		var qs []repositories.QuizQuestion
		for _, l := range p16Pool {
			ref := repositories.SnippetRef{ConceptCode: "prog." + l, Language: l}
			repo.AddSnippet(ref, repositories.Snippet{ConceptName: l, Language: l, Code: "code-" + l, Description: "d"})
			qs = append(qs, repositories.QuizQuestion{
				Language: l, Question: "question-" + l, CorrectOptionID: "a",
				Options: []repositories.QuizOption{{ID: "a", Source: ref}},
			})
		}
		repo.SetQuiz(id, repositories.QuizSource{Questions: qs})

		ctx := lpsvcCtx(t, "u1")
		res := lpsvcMustStart(tt, s, ctx)
		if res.NextTaskID == nil {
			t.Fatal("no task")
		}

		lang := rapid.SampledFrom(p16Pool).Draw(t, "language")
		q, err := s.GetQuestion(ctx, res.Path.ID, *res.NextTaskID, lang)
		if slices.Contains(langs, lang) {
			if err != nil {
				t.Fatalf("language %q in %v: %v", lang, langs, err)
			}
			if want := "question-" + lang; q.Question != want {
				t.Fatalf("question = %q, want %q", q.Question, want)
			}
			return
		}
		if !errors.Is(err, ErrInvalidLanguage) {
			t.Fatalf("language %q outside %v: err = %v, want ErrInvalidLanguage", lang, langs, err)
		}
	})
}
