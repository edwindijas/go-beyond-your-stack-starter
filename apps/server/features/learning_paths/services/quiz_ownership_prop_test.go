package services

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// TestProperty8_OwnershipIsolation validates Property 8.
//
// **Validates: Requirements 3.6, 4.5**
func TestProperty8_OwnershipIsolation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		concepts := lpsvcSolvable(lpsvcDrawConcepts(t))
		repo, _, s := lpsvcFixture(concepts)
		ctxA := lpsvcCtx(t, "user-a")
		ctxB := lpsvcCtx(t, "user-b")

		resA, err := s.StartPath(ctxA, lpsvcSkillID)
		if err != nil {
			t.Fatalf("StartPath a: %v", err)
		}
		rowsA, err := repo.ListPathTasks(ctxA, "user-a", resA.Path.ID)
		if err != nil || len(rowsA) == 0 {
			t.Fatalf("ListPathTasks a: %d rows, %v", len(rowsA), err)
		}

		// Another user may or may not own a path of their own.
		var pathB int64
		if rapid.Bool().Draw(t, "bStarts") {
			resB, err := s.StartPath(ctxB, lpsvcSkillID)
			if err != nil {
				t.Fatalf("StartPath b: %v", err)
			}
			pathB = resB.Path.ID
		}

		// Every task of user-a has a question, so only ownership can hide it.
		repo.SetSkillLanguage(lpsvcSkillID, "go")
		ref := repositories.SnippetRef{ConceptCode: "prog.p8", Language: "go"}
		repo.AddSnippet(ref, repositories.Snippet{ConceptName: "P8", Language: "go", Code: "c", Description: "d"})
		n := rapid.IntRange(2, 8).Draw(t, "options")
		ids := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-z0-9]{1,6}`), n, n, rapid.ID[string]).Draw(t, "ids")
		opts := make([]repositories.QuizOption, n)
		for i, id := range ids {
			opts[i] = repositories.QuizOption{ID: id, Source: ref}
		}
		for _, r := range rowsA {
			if r.TaskID == nil {
				t.Fatalf("task has no definition")
			}
			repo.SetQuiz(*r.TaskID, repositories.QuizSource{Questions: []repositories.QuizQuestion{{
				Language: "go", Question: "Which?", CorrectOptionID: ids[0], Options: opts,
			}}})
		}

		target := rapid.SampledFrom(rowsA).Draw(t, "target")
		// Path id: user-a's path, user-b's own path (when it exists), or a missing one.
		pathIDs := []int64{resA.Path.ID, resA.Path.ID + 100000}
		if pathB != 0 {
			pathIDs = append(pathIDs, pathB)
		}
		pathID := rapid.SampledFrom(pathIDs).Draw(t, "path")
		// A submitted id that is correct, wrong or empty must not matter.
		option := rapid.SampledFrom(append([]string{"", "zz-none"}, ids...)).Draw(t, "option")

		// Baseline: the same calls for a path and task that do not exist.
		_, wantQ := s.GetQuestion(ctxB, resA.Path.ID+200000, target.ID+200000, "")
		_, wantS := s.SubmitAnswer(ctxB, resA.Path.ID+200000, target.ID+200000, option, "")

		before := lpsvcTake(t, repo, "user-a")
		beforeB := lpsvcTake(t, repo, "user-b")

		_, errQ := s.GetQuestion(ctxB, pathID, target.ID, "")
		v, errS := s.SubmitAnswer(ctxB, pathID, target.ID, option, "")

		p8CheckNotFound(t, "GetQuestion", errQ, wantQ)
		p8CheckNotFound(t, "SubmitAnswer", errS, wantS)
		if v.Correct || v.Task != nil || v.Explanation != "" {
			t.Fatalf("verdict for foreign task = %+v, want zero value", v)
		}
		if after := lpsvcTake(t, repo, "user-a"); !reflect.DeepEqual(before, after) {
			t.Fatalf("user-a state changed:\nbefore %+v\nafter  %+v", before, after)
		}
		if after := lpsvcTake(t, repo, "user-b"); !reflect.DeepEqual(beforeB, after) {
			t.Fatalf("user-b state changed:\nbefore %+v\nafter  %+v", beforeB, after)
		}
	})
}

// p8CheckNotFound requires got to be the same not-found error as want.
func p8CheckNotFound(t *rapid.T, name string, got, want error) {
	t.Helper()
	for _, sentinel := range []error{repositories.ErrPathNotFound, repositories.ErrTaskNotFound} {
		if errors.Is(got, sentinel) {
			if fmt.Sprint(got) != fmt.Sprint(sentinel) {
				t.Fatalf("%s: got %q, want %q", name, got, sentinel)
			}
			if !errors.Is(want, repositories.ErrPathNotFound) {
				t.Fatalf("%s: missing-path baseline = %v, want ErrPathNotFound", name, want)
			}
			return
		}
	}
	t.Fatalf("%s: got %v, want ErrPathNotFound or ErrTaskNotFound", name, got)
}
