package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// amKeys collects every object key found in a decoded JSON value.
func amKeys(v any, into map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			into[k] = true
			amKeys(c, into)
		}
	case []any:
		for _, c := range x {
			amKeys(c, into)
		}
	}
}

// Feature: task-workspace-redesign, Property 5: Task data never exposes answer metadata
// Validates: Requirements 3.3, 16.3
func TestAnswerMetadataNeverExposedProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		langs := rapid.SliceOfNDistinct(
			rapid.SampledFrom([]string{"go", "python", "java", "cpp"}), 1, 4,
			func(s string) string { return s },
		).Draw(rt, "languages")
		optionCount := rapid.IntRange(2, 5).Draw(rt, "options")
		useSentinelCorrect := rapid.Bool().Draw(rt, "sentinelCorrect")
		language := rapid.SampledFrom(append([]string{""}, langs...)).Draw(rt, "language")

		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
		defID := int64(10 * 100)
		title, typ, diff := "task", "exercise", levelBasic
		mins := int32(10)
		ref := langs[0]
		repo.SetConceptTasks(10, repositories.TaskRow{
			ConceptName: "concept", ConceptLevel: levelBasic, ConceptCategory: "core",
			TaskID: &defID, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff,
			EstimatedMinutes: &mins, Languages: langs, ReferenceLanguage: &ref,
			HasChoiceQuestion: true,
		})
		repo.SetSkillLanguage(lpsvcSkillID, langs[0])

		var sentinels []string // values that must never appear in a response
		questions := make([]repositories.QuizQuestion, 0, len(langs))
		for li, l := range langs {
			opts := make([]repositories.QuizOption, optionCount)
			for i := range opts {
				code := fmt.Sprintf("prog.zzsrc-%s-%d-%d", l, li, i)
				sref := repositories.SnippetRef{ConceptCode: code, Language: l}
				opts[i] = repositories.QuizOption{ID: fmt.Sprintf("opt%d", i), Source: sref}
				repo.AddSnippet(sref, repositories.Snippet{
					ConceptName: "N", Language: l, Code: fmt.Sprintf("code%d()", i), Description: "d",
				})
				sentinels = append(sentinels, code)
			}
			correct := opts[rapid.IntRange(0, optionCount-1).Draw(rt, "correctIdx")].ID
			if useSentinelCorrect {
				correct = "zzcorrect-" + l
				sentinels = append(sentinels, correct)
			}
			questions = append(questions, repositories.QuizQuestion{
				Language: l, Question: "Which?", CorrectOptionID: correct, Options: opts,
			})
		}
		repo.SetQuiz(defID, repositories.QuizSource{
			SkillLanguage: langs[0], ReferenceLanguage: langs[0], Questions: questions,
		})

		ctx := lpsvcCtx(t, "u1")
		res := lpsvcMustStart(t, s, ctx)
		if res.NextTaskID == nil {
			rt.Fatal("no task")
		}

		ov, err := s.GetTaskOverview(ctx, res.Path.ID, *res.NextTaskID)
		if err != nil {
			rt.Fatalf("GetTaskOverview: %v", err)
		}
		q, err := s.GetQuestion(ctx, res.Path.ID, *res.NextTaskID, language)
		if err != nil {
			rt.Fatalf("GetQuestion(%q): %v", language, err)
		}

		for name, v := range map[string]any{"overview": ov, "question": q} {
			b, err := json.Marshal(v)
			if err != nil {
				rt.Fatalf("marshal %s: %v", name, err)
			}
			var generic any
			if err := json.Unmarshal(b, &generic); err != nil {
				rt.Fatalf("unmarshal %s: %v", name, err)
			}
			keys := map[string]bool{}
			amKeys(generic, keys)
			for _, k := range []string{"answer", "source", "correct_option_id"} {
				if keys[k] {
					rt.Fatalf("%s exposes key %q: %s", name, k, b)
				}
			}
			for _, secret := range sentinels {
				if strings.Contains(string(b), secret) {
					rt.Fatalf("%s exposes %q: %s", name, secret, b)
				}
			}
		}
	})
}
