package repositories_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

func TestListPathTasksDefinitionFields(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	if _, err := f.pool.Exec(ctx,
		`UPDATE concept_tasks SET tags = '["memory","basics"]'::jsonb,
		   answer = '{"languages": ["python","go"], "reference_language": "python"}'::jsonb,
		   multiple_choice = $1::jsonb WHERE concept_id = $2`, goodChoice, f.concepts["basic-early"]); err != nil {
		t.Fatal(err)
	}
	p := f.startAll(t, user)
	tasks := mustTasks(t, f, user, p.ID)

	first := tasks[0]
	if len(first.Languages) != 2 || first.Languages[0] != "python" || first.Languages[1] != "go" {
		t.Fatalf("languages = %v", first.Languages)
	}
	if first.ReferenceLanguage == nil || *first.ReferenceLanguage != "python" {
		t.Fatalf("reference language = %v", first.ReferenceLanguage)
	}
	if len(first.Tags) != 2 || first.Tags[0] != "memory" || !first.HasChoiceQuestion {
		t.Fatalf("tags = %v, has choice = %v", first.Tags, first.HasChoiceQuestion)
	}

	// Defaults ('{}' answer, '[]' choices) and a row without a definition.
	second := tasks[1]
	if len(second.Languages) != 0 || second.ReferenceLanguage != nil || len(second.Tags) != 0 || second.HasChoiceQuestion {
		t.Fatalf("defaults = %+v", second)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE user_path_tasks SET task_id = NULL WHERE id = $1`, tasks[2].ID); err != nil {
		t.Fatal(err)
	}
	legacy := mustTasks(t, f, user, p.ID)[2]
	if legacy.Languages != nil || legacy.ReferenceLanguage != nil || legacy.Tags != nil || legacy.HasChoiceQuestion {
		t.Fatalf("legacy = %+v", legacy)
	}
}

func TestSubmissionsRoundTripAndIsolation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	alice, bob := f.newUser(t), f.newUser(t)
	ap, bp := f.startAll(t, alice), f.startAll(t, bob)
	at, bt := mustTasks(t, f, alice, ap.ID)[0], mustTasks(t, f, bob, bp.ID)[0]

	if _, ok, err := f.repo.LatestSubmission(ctx, alice, ap.ID, at.ID); err != nil || ok {
		t.Fatalf("empty latest = %v, %v", ok, err)
	}
	first, err := f.repo.CreateSubmission(ctx, alice, ap.ID, at.ID, at.ConceptID, "go", "package a")
	if err != nil {
		t.Fatalf("CreateSubmission: %v", err)
	}
	if first.ID == 0 || first.Status != "pending" || first.Language != "go" || first.Code != "package a" || first.CreatedAt.IsZero() {
		t.Fatalf("first = %+v", first)
	}
	second, err := f.repo.CreateSubmission(ctx, alice, ap.ID, at.ID, at.ConceptID, "python", "print(1)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.CreateSubmission(ctx, bob, bp.ID, bt.ID, bt.ConceptID, "go", "package b"); err != nil {
		t.Fatal(err)
	}

	got, ok, err := f.repo.LatestSubmission(ctx, alice, ap.ID, at.ID)
	if err != nil || !ok || got.ID != second.ID || got.Code != "print(1)" || got.Language != "python" {
		t.Fatalf("latest = %+v, %v, %v", got, ok, err)
	}
	if n := f.count(t, `SELECT count(*) FROM task_submissions WHERE task_id = $1`, at.ID); n != 2 {
		t.Fatalf("stored for task = %d, want 2", n)
	}
	// Submitting leaves the task incomplete.
	if mustTasks(t, f, alice, ap.ID)[0].Completed {
		t.Fatal("submission completed the task")
	}
	// Bob never reads Alice's submission, even with her ids.
	if _, ok, err := f.repo.LatestSubmission(ctx, bob, ap.ID, at.ID); err != nil || ok {
		t.Fatalf("bob read alice: %v, %v", ok, err)
	}
}

func TestCreateSubmissionRejectsForeignOrMismatchedTask(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	alice, bob := f.newUser(t), f.newUser(t)
	ap := f.startAll(t, alice)
	at := mustTasks(t, f, alice, ap.ID)[0]

	// Another user's task, a wrong concept and a missing task all give ErrTaskNotFound.
	cases := map[string]func() error{
		"foreign": func() error {
			_, err := f.repo.CreateSubmission(ctx, bob, ap.ID, at.ID, at.ConceptID, "go", "x")
			return err
		},
		"wrong concept": func() error {
			_, err := f.repo.CreateSubmission(ctx, alice, ap.ID, at.ID, at.ConceptID+1000, "go", "x")
			return err
		},
		"missing task": func() error {
			_, err := f.repo.CreateSubmission(ctx, alice, ap.ID, at.ID+100000, at.ConceptID, "go", "x")
			return err
		},
	}
	for name, run := range cases {
		if err := run(); !errors.Is(err, repositories.ErrTaskNotFound) {
			t.Errorf("%s: err = %v, want ErrTaskNotFound", name, err)
		}
	}
	if n := f.count(t, `SELECT count(*) FROM task_submissions`); n != 0 {
		t.Fatalf("stored = %d, want 0", n)
	}
}
