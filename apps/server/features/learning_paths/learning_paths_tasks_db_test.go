package learningpaths_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// insertConceptWithTask adds a concept and, when withTask is set, one seeded
// task for it. It returns the concept id and the task id (0 without a task).
func insertConceptWithTask(t *testing.T, f fixture, slug, level string, order int, withTask bool) (conceptID, taskID int64) {
	t.Helper()
	ctx := context.Background()
	err := f.pool.QueryRow(ctx, `INSERT INTO programming_concepts (code, name, slug, description, level, category, learning_order)
		VALUES ('prog.core.'||$1::text, $1, $1, 'desc', $2::concept_level, 'core', $3) RETURNING id`, slug, level, order).Scan(&conceptID)
	if err != nil {
		t.Fatalf("insert concept %s: %v", slug, err)
	}
	if !withTask {
		return conceptID, 0
	}
	err = f.pool.QueryRow(ctx, `INSERT INTO concept_tasks (code, concept_id, title, task_type, difficulty, estimated_minutes, description, question, expected_outcome)
		VALUES ('prog.core.'||$1::text||'.task', $2, 'Practise '||$1::text, 'code-writing', 'beginner', 10, 'd', 'q', 'o') RETURNING id`, slug, conceptID).Scan(&taskID)
	if err != nil {
		t.Fatalf("insert task %s: %v", slug, err)
	}
	return conceptID, taskID
}

func TestGeneratePathAssignsSeededTasksInLearningOrder(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	// Passed in a different order than the learning order on purpose.
	adv, advTask := insertConceptWithTask(t, f, "advanced-one", "advanced", 1, true)
	late, lateTask := insertConceptWithTask(t, f, "basic-late", "basic", 20, true)
	early, earlyTask := insertConceptWithTask(t, f, "basic-early", "basic", 5, true)
	bare, _ := insertConceptWithTask(t, f, "no-task", "basic", 1, false)

	repo := repositories.New(f.pool)
	var uid string
	if err := f.pool.QueryRow(ctx, `SELECT $1::uuid::text`, f.owner).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	p, err := repo.CreatePathWithTasks(ctx, uid, f.skillID, []int64{adv, late, bare, early})
	if err != nil {
		t.Fatalf("CreatePathWithTasks: %v", err)
	}
	if p.TaskCount != 3 {
		t.Fatalf("TaskCount = %d, want 3 (the concept without a task adds none)", p.TaskCount)
	}
	rows, err := f.q.GetUserPathTasks(ctx, db.GetUserPathTasksParams{PathID: p.ID, UserID: f.owner})
	if err != nil {
		t.Fatal(err)
	}
	wantTasks := []int64{earlyTask, lateTask, advTask}
	wantConcepts := []int64{early, late, adv}
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	for i, r := range rows {
		if !r.TaskID.Valid || r.TaskID.Int64 != wantTasks[i] || r.ConceptID != wantConcepts[i] || int(r.Sequence) != i+1 || r.Completed {
			t.Errorf("row %d = task %v concept %d seq %d completed %v, want task %d concept %d seq %d",
				i, r.TaskID, r.ConceptID, r.Sequence, r.Completed, wantTasks[i], wantConcepts[i], i+1)
		}
	}
	if !rows[0].TaskTitle.Valid || rows[0].TaskTitle.String != "Practise basic-early" {
		t.Errorf("task title is read from concept_tasks, got %+v", rows[0].TaskTitle)
	}

	// Completion is tracked per assigned task.
	if _, err := f.q.CompleteUserPathTask(ctx, db.CompleteUserPathTaskParams{ID: rows[1].ID, UserID: f.owner}); err != nil {
		t.Fatal(err)
	}
	after, err := f.q.GetUserPathTasks(ctx, db.GetUserPathTasksParams{PathID: p.ID, UserID: f.owner})
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range after {
		if r.Completed != (i == 1) {
			t.Errorf("row %d completed = %v after completing only row 1", i, r.Completed)
		}
	}
}

func TestGeneratePathEmptyAndUnknownSkill(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	repo := repositories.New(f.pool)
	var uid string
	if err := f.pool.QueryRow(ctx, `SELECT $1::uuid::text`, f.owner).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	p, err := repo.CreatePathWithTasks(ctx, uid, f.skillID, nil)
	if err != nil || p.TaskCount != 0 {
		t.Fatalf("empty gap: %+v, %v", p, err)
	}
	_, err = repo.CreatePathWithTasks(ctx, uid, f.skillID+1000, []int64{f.concept1})
	if !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("unknown skill: want ErrSkillNotFound, got %v", err)
	}
	var n int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM user_path`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("user_path rows = %d (err %v), want 1: a failed call leaves no path", n, err)
	}
}

func TestTaskMustBelongToConcept(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, task := insertConceptWithTask(t, f, "owner-concept", "basic", 1, true)
	p, err := f.q.CreateUserPath(ctx, db.CreateUserPathParams{UserID: f.owner, SkillID: f.skillID})
	if err != nil {
		t.Fatal(err)
	}
	// concept1 does not own the task.
	_, err = f.pool.Exec(ctx, `INSERT INTO user_path_tasks (path_id, concept_id, task_id) VALUES ($1, $2, $3)`, p.ID, f.concept1, task)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("mismatched task and concept: want foreign key violation, got %v", err)
	}
}

func TestLegacyTasklessRowsStillWork(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p, err := f.q.CreateUserPath(ctx, db.CreateUserPathParams{UserID: f.owner, SkillID: f.skillID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.owner, ConceptID: f.concept1}); err != nil {
		t.Fatal(err)
	}
	_, err = f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.owner, ConceptID: f.concept1})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("duplicate task-less row: want unique violation, got %v", err)
	}
}
