package services

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

var p6Languages = []string{"go", "python", "java", "rust", "typescript", "ruby"}

// p6Language draws a language from the pool, or "" for no language.
func p6Language(label string) *rapid.Generator[string] {
	return rapid.SampledFrom(append([]string{""}, p6Languages...))
}

// p6Questions draws questions with distinct languages in a random order.
func p6Questions() *rapid.Generator[[]repositories.QuizQuestion] {
	return rapid.Custom(func(t *rapid.T) []repositories.QuizQuestion {
		langs := rapid.SliceOfNDistinct(rapid.SampledFrom(p6Languages), 0, len(p6Languages), rapid.ID[string]).Draw(t, "langs")
		qs := make([]repositories.QuizQuestion, 0, len(langs))
		for _, l := range langs {
			qs = append(qs, repositories.QuizQuestion{Language: l, Question: "q-" + l, CorrectOptionID: "a"})
		}
		return qs
	})
}

// Feature: task-solving-verification, Property 6: Question selection by language
//
// **Validates: Requirements 3.3, 3.4**
func TestProp_SelectQuestionByLanguage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		qs := p6Questions().Draw(t, "questions")
		src := repositories.QuizSource{
			SkillLanguage:     p6Language("skill").Draw(t, "skill"),
			ReferenceLanguage: p6Language("ref").Draw(t, "ref"),
			Questions:         qs,
		}
		find := func(lang string) (repositories.QuizQuestion, bool) {
			if lang == "" {
				return repositories.QuizQuestion{}, false
			}
			for _, q := range qs {
				if q.Language == lang {
					return q, true
				}
			}
			return repositories.QuizQuestion{}, false
		}

		want, ok := find(src.SkillLanguage)
		if !ok {
			want, ok = find(src.ReferenceLanguage)
		}

		got, gotOK := selectQuestion(src, "")
		if gotOK != ok {
			t.Fatalf("found = %v, want %v (src %+v)", gotOK, ok, src)
		}
		if ok && got.Language != want.Language {
			t.Fatalf("language = %q, want %q", got.Language, want.Language)
		}
		if !ok && got.Language != "" {
			t.Fatalf("not found returned a question: %+v", got)
		}
	})
}
