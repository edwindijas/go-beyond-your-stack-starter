package repositories_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

const goodChoice = `[{
  "language": "go",
  "question": "Which snippet declares a constant?",
  "correct_option_id": "a",
  "options": [
    {"id": "a", "source": {"concept_id": "prog.core.basic-early", "language": "go"}},
    {"id": "b", "source": {"concept_id": "prog.core.basic-late", "language": "python"}}
  ]
}]`

// setTaskQuiz stores answer and multiple_choice on the task of the concept.
func (f fixture) setTaskQuiz(t tb, slug, answer, choice string) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`UPDATE concept_tasks SET answer = $1::jsonb, multiple_choice = $2::jsonb WHERE concept_id = $3`,
		answer, choice, f.concepts[slug])
	if err != nil {
		t.Fatalf("set quiz: %v", err)
	}
}

func (f fixture) addSnippet(t tb, slug, lang, code, desc string) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO concept_snippets (concept_id, language, code, description) VALUES ($1, $2, $3, $4)`,
		f.concepts[slug], lang, code, desc)
	if err != nil {
		t.Fatalf("add snippet: %v", err)
	}
}

func TestGetQuizSource(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	if _, err := f.pool.Exec(ctx, `UPDATE skills SET language_slug = 'go' WHERE id = $1`, f.skillID); err != nil {
		t.Fatal(err)
	}
	f.setTaskQuiz(t, "basic-early", `{"reference_language": "python"}`, goodChoice)
	p := f.startAll(t, user)
	tasks := mustTasks(t, f, user, p.ID)

	src, err := f.repo.GetQuizSource(ctx, user, p.ID, tasks[0].ID)
	if err != nil {
		t.Fatalf("GetQuizSource: %v", err)
	}
	if src.Completed || src.SkillLanguage != "go" || src.ReferenceLanguage != "python" || len(src.Questions) != 1 {
		t.Fatalf("source = %+v", src)
	}
	q := src.Questions[0]
	if q.Language != "go" || q.Question == "" || q.CorrectOptionID != "a" || len(q.Options) != 2 {
		t.Fatalf("question = %+v", q)
	}
	want := repositories.SnippetRef{ConceptCode: "prog.core.basic-late", Language: "python"}
	if q.Options[1].ID != "b" || q.Options[1].Source != want {
		t.Fatalf("option b = %+v", q.Options[1])
	}

	// Completed flag follows the task.
	if err := f.repo.CompleteTask(ctx, user, p.ID, tasks[0].ID); err != nil {
		t.Fatal(err)
	}
	if src, err := f.repo.GetQuizSource(ctx, user, p.ID, tasks[0].ID); err != nil || !src.Completed {
		t.Fatalf("after completing: %+v, %v", src, err)
	}

	// Defaults: empty answer and no questions, and no skill language.
	if _, err := f.pool.Exec(ctx, `UPDATE skills SET language_slug = NULL WHERE id = $1`, f.skillID); err != nil {
		t.Fatal(err)
	}
	src, err = f.repo.GetQuizSource(ctx, user, p.ID, tasks[1].ID)
	if err != nil || src.SkillLanguage != "" || src.ReferenceLanguage != "" || len(src.Questions) != 0 {
		t.Fatalf("defaults = %+v, %v", src, err)
	}

	// A legacy row without a task definition has no questions.
	if _, err := f.pool.Exec(ctx, `UPDATE user_path_tasks SET task_id = NULL WHERE id = $1`, tasks[2].ID); err != nil {
		t.Fatal(err)
	}
	src, err = f.repo.GetQuizSource(ctx, user, p.ID, tasks[2].ID)
	if err != nil || len(src.Questions) != 0 {
		t.Fatalf("legacy row = %+v, %v", src, err)
	}
}

func TestGetQuizSourceOwnershipMiss(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	alice, bob := f.newUser(t), f.newUser(t)
	pa, pb := f.startAll(t, alice), f.startAll(t, bob)
	at, bt := mustTasks(t, f, alice, pa.ID), mustTasks(t, f, bob, pb.ID)

	for name, c := range map[string]struct {
		user         string
		path, taskID int64
	}{
		"other user":         {bob, pa.ID, at[0].ID},
		"task of other path": {alice, pa.ID, bt[0].ID},
		"missing task":       {alice, pa.ID, at[0].ID + 100000},
		"missing path":       {alice, pa.ID + 100000, at[0].ID},
	} {
		if _, err := f.repo.GetQuizSource(ctx, c.user, c.path, c.taskID); !errors.Is(err, repositories.ErrTaskNotFound) {
			t.Errorf("%s: want ErrTaskNotFound, got %v", name, err)
		}
	}
	if _, err := f.repo.GetQuizSource(ctx, "not-a-uuid", pa.ID, at[0].ID); err == nil {
		t.Error("malformed user id: want an error")
	}
}

func TestGetQuizSourceCorruptData(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	p := f.startAll(t, user)
	task := mustTasks(t, f, user, p.ID)[0]

	for name, c := range map[string]struct{ answer, choice string }{
		"no options":            {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[]}]`},
		"missing options key":   {`{}`, `[{"language":"go","question":"q","correct_option_id":"a"}]`},
		"option without id":     {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[{"source":{"concept_id":"c","language":"go"}}]}]`},
		"option empty id":       {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[{"id":"","source":{"concept_id":"c","language":"go"}}]}]`},
		"option without source": {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[{"id":"a"}]}]`},
		"source without code":   {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[{"id":"a","source":{"language":"go"}}]}]`},
		"source without lang":   {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[{"id":"a","source":{"concept_id":"c"}}]}]`},
		"wrong shape":           {`{}`, `{"not":"an array"}`},
		"bad answer shape":      {`[]`, `[]`},
		"second question bad":   {`{}`, `[{"language":"go","question":"q","correct_option_id":"a","options":[{"id":"a","source":{"concept_id":"c","language":"go"}}]},{"language":"python","question":"q","correct_option_id":"a","options":[]}]`},
	} {
		f.setTaskQuiz(t, learningOrder[0], c.answer, c.choice)
		if _, err := f.repo.GetQuizSource(ctx, user, p.ID, task.ID); !errors.Is(err, repositories.ErrCorruptQuestion) {
			t.Errorf("%s: want ErrCorruptQuestion, got %v", name, err)
		}
	}

	// An empty list is valid and means no questions.
	f.setTaskQuiz(t, learningOrder[0], `{}`, `[]`)
	if src, err := f.repo.GetQuizSource(ctx, user, p.ID, task.ID); err != nil || len(src.Questions) != 0 {
		t.Fatalf("empty list = %+v, %v", src, err)
	}
}

func TestListSnippets(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.addSnippet(t, "basic-early", "go", "const x = 1", "A constant")
	f.addSnippet(t, "basic-early", "python", "X = 1", "A module constant")
	f.addSnippet(t, "basic-late", "go", "var y int", "A variable")

	early := repositories.SnippetRef{ConceptCode: "prog.core.basic-early", Language: "go"}
	latePy := repositories.SnippetRef{ConceptCode: "prog.core.basic-late", Language: "python"} // no row
	late := repositories.SnippetRef{ConceptCode: "prog.core.basic-late", Language: "go"}
	unknown := repositories.SnippetRef{ConceptCode: "prog.core.nope", Language: "go"}

	got, err := f.repo.ListSnippets(ctx, []repositories.SnippetRef{early, late, latePy, unknown})
	if err != nil {
		t.Fatalf("ListSnippets: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d snippets, want 2 (missing pointers are absent): %+v", len(got), got)
	}
	if s := got[early]; s.Code != "const x = 1" || s.Description != "A constant" || s.ConceptName != "basic-early" || s.Language != "go" {
		t.Fatalf("early = %+v", s)
	}
	if s := got[late]; s.Code != "var y int" || s.ConceptName != "basic-late" {
		t.Fatalf("late = %+v", s)
	}
	for _, missing := range []repositories.SnippetRef{latePy, unknown} {
		if _, ok := got[missing]; ok {
			t.Errorf("pointer %+v must be absent", missing)
		}
	}

	// Duplicate pointers resolve once; no pointers resolve to an empty map.
	if got, err := f.repo.ListSnippets(ctx, []repositories.SnippetRef{early, early}); err != nil || len(got) != 1 {
		t.Fatalf("duplicates = %+v, %v", got, err)
	}
	if got, err := f.repo.ListSnippets(ctx, nil); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("no refs = %#v, %v", got, err)
	}
}

func TestCompleteTaskKeepsCompletedAt(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	p := f.startAll(t, user)
	id := mustTasks(t, f, user, p.ID)[0].ID

	if err := f.repo.CompleteTask(ctx, user, p.ID, id); err != nil {
		t.Fatal(err)
	}
	var first string
	if err := f.pool.QueryRow(ctx, `SELECT completed_at::text FROM user_path_tasks WHERE id = $1`, id).Scan(&first); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.CompleteTask(ctx, user, p.ID, id); err != nil {
		t.Fatalf("second completion must succeed: %v", err)
	}
	var second string
	if err := f.pool.QueryRow(ctx, `SELECT completed_at::text FROM user_path_tasks WHERE id = $1`, id).Scan(&second); err != nil {
		t.Fatal(err)
	}
	if first == "" || first != second {
		t.Fatalf("completed_at changed from %q to %q", first, second)
	}
}

// A failure in the path sync, the second statement of CompleteTask, must roll
// back the task update made by the first.
func TestCompleteTaskRollsBackWhenPathSyncFails(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	p := f.startAll(t, user)
	id := mustTasks(t, f, user, p.ID)[0].ID

	// SyncUserPathCompleted always updates the path row, so a failing trigger on
	// user_path injects the failure. The trigger goes with the table on cleanup.
	if _, err := f.pool.Exec(ctx, `
CREATE FUNCTION fail_path_sync() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'injected path sync failure'; END $$;
CREATE TRIGGER fail_path_sync BEFORE UPDATE ON user_path
    FOR EACH ROW EXECUTE FUNCTION fail_path_sync();`); err != nil {
		t.Fatalf("install trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `DROP TABLE IF EXISTS task_submissions; DROP TABLE IF EXISTS user_path_tasks; DROP TABLE IF EXISTS user_path CASCADE; DROP FUNCTION IF EXISTS fail_path_sync()`)
	})

	err := f.repo.CompleteTask(ctx, user, p.ID, id)
	if err == nil || errors.Is(err, repositories.ErrTaskNotFound) {
		t.Fatalf("want the injected sync error, got %v", err)
	}
	for _, r := range mustTasks(t, f, user, p.ID) {
		if r.Completed || r.CompletedAt != nil {
			t.Fatalf("task %d kept the update after the failed sync: %+v", r.ID, r)
		}
	}
}
