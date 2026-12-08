package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// p5HasKey reports whether any JSON object in v has the given key.
func p5HasKey(v any, key string) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if k == key || p5HasKey(c, key) {
				return true
			}
		}
	case []any:
		for _, c := range x {
			if p5HasKey(c, key) {
				return true
			}
		}
	}
	return false
}

func p5JSON(rt *rapid.T, v any) (string, any) {
	b, err := json.Marshal(v)
	if err != nil {
		rt.Fatalf("marshal: %v", err)
	}
	var generic any
	if err := json.Unmarshal(b, &generic); err != nil {
		rt.Fatalf("unmarshal: %v", err)
	}
	return string(b), generic
}

// Feature: task-solving-verification, Property 5: Responses never leak the answer
//
// **Validates: Requirements 3.2, 5.2, 11.2**
func TestP5ResponsesNeverLeakTheAnswer(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(2, 6).Draw(rt, "options")
		correctIdx := rapid.IntRange(0, n-1).Draw(rt, "correct")
		wrongIdx := (correctIdx + rapid.IntRange(1, n-1).Draw(rt, "offset")) % n

		repo, _, s := lpsvcFixture([]lpsvcConcept{{id: 10, level: levelBasic, tasks: 1}})
		repo.SetSkillLanguage(lpsvcSkillID, "go")
		ctx := lpsvcCtx(t, "u1")
		res := lpsvcMustStart(t, s, ctx)
		if res.NextTaskID == nil {
			rt.Fatal("no task")
		}
		opts := make([]repositories.QuizOption, n)
		for i := range opts {
			ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.p5concept%d", i), Language: "go"}
			opts[i] = repositories.QuizOption{ID: fmt.Sprintf("p5opt%d", i), Source: ref}
			repo.AddSnippet(ref, repositories.Snippet{
				ConceptName: fmt.Sprintf("P5Name%d", i), Language: "go",
				Code:        fmt.Sprintf("p5code%d()", i),
				Description: fmt.Sprintf("p5desc-%d-zz", i),
			})
		}
		repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{
			{Language: "go", Question: "Which?", CorrectOptionID: opts[correctIdx].ID, Options: opts},
		}})

		// Question response.
		q, err := s.GetQuestion(ctx, res.Path.ID, *res.NextTaskID, "")
		if err != nil {
			rt.Fatalf("GetQuestion: %v", err)
		}
		raw, generic := p5JSON(rt, q)
		for _, key := range []string{"correct_option_id", "source", "description"} {
			if p5HasKey(generic, key) {
				rt.Fatalf("question leaks key %q: %s", key, raw)
			}
		}
		for i := 0; i < n; i++ {
			for _, secret := range []string{fmt.Sprintf("p5desc-%d-zz", i), fmt.Sprintf("prog.p5concept%d", i)} {
				if strings.Contains(raw, secret) {
					rt.Fatalf("question leaks %q: %s", secret, raw)
				}
			}
		}

		// Task overview response.
		ov, err := s.GetTaskOverview(ctx, res.Path.ID, *res.NextTaskID)
		if err != nil {
			rt.Fatalf("GetTaskOverview: %v", err)
		}
		raw, generic = p5JSON(rt, ov)
		for _, key := range []string{"answer", "multiple_choice", "correct_option_id"} {
			if p5HasKey(generic, key) {
				rt.Fatalf("task overview leaks key %q: %s", key, raw)
			}
		}

		// Incorrect verdict.
		v, err := s.SubmitAnswer(ctx, res.Path.ID, *res.NextTaskID, opts[wrongIdx].ID, "")
		if err != nil {
			rt.Fatalf("SubmitAnswer: %v", err)
		}
		if v.Correct {
			rt.Fatal("expected incorrect verdict")
		}
		raw, generic = p5JSON(rt, v)
		if p5HasKey(generic, "correct_option_id") {
			rt.Fatalf("verdict leaks correct_option_id: %s", raw)
		}
		if strings.Contains(raw, opts[correctIdx].ID) {
			rt.Fatalf("verdict contains correct option id %q: %s", opts[correctIdx].ID, raw)
		}
		for i := 0; i < n; i++ {
			desc := fmt.Sprintf("p5desc-%d-zz", i)
			if has := strings.Contains(raw, desc); has != (i == wrongIdx) {
				rt.Fatalf("verdict contains %q = %v, chosen option %d: %s", desc, has, wrongIdx, raw)
			}
		}
	})
}
