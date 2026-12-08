package learningpaths_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// p9Fixture is a started path whose first task has a generated question.
type p9Fixture struct {
	mux      *http.ServeMux
	repo     *fakerepo.Repo
	pathID   int64
	answer   string // answer URL of the first task
	optionID []string
	correct  string
}

// p9Setup builds a fresh fake-repo server with a question of the given option
// ids. The option at index correctIdx is the correct one.
func p9Setup(t *testing.T, ids []string, correctIdx int) p9Fixture {
	t.Helper()
	mux, repo := ovServerRepo()
	repo.SetSkillLanguage(1, "go")
	opts := make([]repositories.QuizOption, len(ids))
	for i, id := range ids {
		ref := repositories.SnippetRef{ConceptCode: fmt.Sprintf("prog.c%d", i), Language: "go"}
		opts[i] = repositories.QuizOption{ID: id, Source: ref}
		repo.AddSnippet(ref, repositories.Snippet{
			ConceptName: fmt.Sprintf("C%d", i), Language: "go",
			Code: fmt.Sprintf("code-%d", i), Description: fmt.Sprintf("desc-%d", i),
		})
	}
	repo.SetQuiz(10*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
		Language: "go", Question: "Which?", CorrectOptionID: ids[correctIdx], Options: opts,
	}}})
	repo.SetQuiz(11*100, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
		Language: "go", Question: "Which?", CorrectOptionID: ids[correctIdx], Options: opts,
	}}})
	started, _ := ovStartPath(t, mux, ovOwner)
	return p9Fixture{
		mux: mux, repo: repo, pathID: started.Data.ID, optionID: ids, correct: ids[correctIdx],
		answer: fmt.Sprintf("%s/%d/tasks/%d/answer", ovBase, started.Data.ID, *started.Data.NextTaskID),
	}
}

func (f p9Fixture) tasks(t *rapid.T) []repositories.TaskRow {
	rows, err := f.repo.ListPathTasks(context.Background(), ovOwner, f.pathID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	return rows
}

func p9Contains(set []string, s string) bool {
	for _, v := range set {
		if v == s {
			return true
		}
	}
	return false
}

// p9Body draws a request body that must be rejected for the given options.
func p9Body(t *rapid.T, opts []string) string {
	marshal := func(m map[string]any) string {
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return string(b)
	}
	extraKey := rapid.OneOf(
		rapid.Just("completed"),
		rapid.Just("correct"),
		rapid.StringMatching(`[a-z_]{1,12}`).Filter(func(s string) bool { return s != "option_id" }),
	).Draw(t, "extraKey")
	extraVal := rapid.OneOf(
		rapid.Just[any](true),
		rapid.Just[any](false),
		rapid.Map(rapid.IntRange(-5, 5), func(i int) any { return i }),
		rapid.Map(rapid.String(), func(s string) any { return s }),
	).Draw(t, "extraVal")

	switch rapid.IntRange(0, 4).Draw(t, "kind") {
	case 0: // unknown field next to a valid option id
		return marshal(map[string]any{"option_id": rapid.SampledFrom(opts).Draw(t, "valid"), extraKey: extraVal})
	case 1: // missing option_id, possibly with an unknown field
		if rapid.Bool().Draw(t, "withExtra") {
			return marshal(map[string]any{extraKey: extraVal})
		}
		return "{}"
	case 2: // empty option_id
		return marshal(map[string]any{"option_id": ""})
	case 3: // option_id is not an option
		bad := rapid.String().Filter(func(s string) bool { return s != "" && !p9Contains(opts, s) }).Draw(t, "bad")
		return marshal(map[string]any{"option_id": bad})
	default: // unknown field next to an empty option_id
		return marshal(map[string]any{"option_id": "", extraKey: extraVal})
	}
}

// Feature: task-solving-verification, Property 9: Invalid submissions are rejected without effect
//
// **Validates: Requirements 4.3, 4.4**
func TestProp_InvalidSubmissionsRejectedWithoutEffect(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		ids := rapid.SliceOfNDistinct(
			rapid.StringMatching(`[a-z0-9]{1,6}`), 2, 8, func(s string) string { return s },
		).Draw(rt, "optionIDs")
		f := p9Setup(t, ids, rapid.IntRange(0, len(ids)-1).Draw(rt, "correctIdx"))
		before := f.tasks(rt)

		body := p9Body(rt, ids)
		rec := ovDo(f.mux, http.MethodPost, f.answer, ovOwner, body)
		if rec.Code != http.StatusUnprocessableEntity {
			rt.Fatalf("body %q: want 422, got %d: %s", body, rec.Code, rec.Body)
		}
		if env := ovEnv(t, rec); *env.Success {
			rt.Fatalf("body %q: want failure envelope: %s", body, rec.Body)
		}
		if after := f.tasks(rt); !reflect.DeepEqual(before, after) {
			rt.Fatalf("body %q changed tasks:\nbefore %+v\nafter  %+v", body, before, after)
		}
	}) // rapid runs 100 checks by default
}
