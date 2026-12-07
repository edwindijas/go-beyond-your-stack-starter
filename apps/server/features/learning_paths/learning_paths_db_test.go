package learning_paths_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/testdb"
)

type fixture struct {
	q                  *db.Queries
	pool               *pgxpool.Pool
	owner, other       pgtype.UUID
	skillID            int64
	concept1, concept2 int64
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	f := fixture{q: db.New(pool), pool: pool}
	for _, dst := range []*pgtype.UUID{&f.owner, &f.other} {
		err := pool.QueryRow(ctx, `INSERT INTO users (first_name, last_name, email, password_hash)
			VALUES ('A', 'B', gen_random_uuid()::text || '@example.com', 'x') RETURNING id`).Scan(dst)
		if err != nil {
			t.Fatalf("insert user: %v", err)
		}
	}
	if err := pool.QueryRow(ctx, `INSERT INTO skills (name) VALUES ('Go') RETURNING id`).Scan(&f.skillID); err != nil {
		t.Fatalf("insert skill: %v", err)
	}
	for i, dst := range []*int64{&f.concept1, &f.concept2} {
		slug := []string{"variables", "loops"}[i]
		err := pool.QueryRow(ctx, `INSERT INTO programming_concepts (code, name, slug, description, level, category)
			VALUES ('prog.basic.'||$1::text, $1, $1, 'desc', 'basic', 'core') RETURNING id`, slug).Scan(dst)
		if err != nil {
			t.Fatalf("insert concept: %v", err)
		}
	}
	return f
}

func TestUserPathLifecycle(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	p, err := f.q.CreateUserPath(ctx, db.CreateUserPathParams{UserID: f.owner, SkillID: f.skillID})
	if err != nil {
		t.Fatalf("CreateUserPath: %v", err)
	}
	if p.Completed || p.SkillName != "Go" {
		t.Fatalf("unexpected path: %+v", p)
	}

	// Only the owner can see or change the path.
	if _, err := f.q.GetUserPath(ctx, db.GetUserPathParams{ID: p.ID, UserID: f.other}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("non-owner GetUserPath: want ErrNoRows, got %v", err)
	}
	if _, err := f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.other, ConceptID: f.concept1}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("non-owner CreateUserPathTask: want ErrNoRows, got %v", err)
	}

	t1, err := f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.owner, ConceptID: f.concept1})
	if err != nil {
		t.Fatalf("CreateUserPathTask: %v", err)
	}
	if t1.Completed || t1.ConceptName != "variables" {
		t.Fatalf("unexpected task: %+v", t1)
	}
	t2, err := f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.owner, ConceptID: f.concept2})
	if err != nil {
		t.Fatal(err)
	}

	// Duplicate concept in the same path is rejected.
	_, err = f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.owner, ConceptID: f.concept1})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("duplicate task: want unique violation, got %v", err)
	}

	// Unknown concept is rejected by the foreign key.
	_, err = f.q.CreateUserPathTask(ctx, db.CreateUserPathTaskParams{PathID: p.ID, UserID: f.owner, ConceptID: 999999})
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("unknown concept: want FK violation, got %v", err)
	}

	// A path with open tasks cannot be completed.
	if _, err := f.q.UpdateUserPath(ctx, db.UpdateUserPathParams{ID: p.ID, UserID: f.owner, Completed: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("complete with open tasks: want ErrNoRows, got %v", err)
	}

	done, err := f.q.CompleteUserPathTask(ctx, db.CompleteUserPathTaskParams{ID: t1.ID, UserID: f.owner})
	if err != nil || !done.Completed || !done.UpdatedAt.After(t1.UpdatedAt) {
		t.Fatalf("CompleteUserPathTask: %+v, %v", done, err)
	}
	if _, err := f.q.CompleteUserPathTask(ctx, db.CompleteUserPathTaskParams{ID: t2.ID, UserID: f.other}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("non-owner complete: want ErrNoRows, got %v", err)
	}

	prog, err := f.q.GetUserPathProgress(ctx, db.GetUserPathProgressParams{ID: p.ID, UserID: f.owner})
	if err != nil || prog.TotalTasks != 2 || prog.CompletedTasks != 1 || prog.RemainingTasks != 1 {
		t.Fatalf("progress: %+v, %v", prog, err)
	}

	if _, err := f.q.UpdateUserPathTask(ctx, db.UpdateUserPathTaskParams{ID: t2.ID, UserID: f.owner, Completed: true}); err != nil {
		t.Fatal(err)
	}
	up, err := f.q.UpdateUserPath(ctx, db.UpdateUserPathParams{ID: p.ID, UserID: f.owner, Completed: true})
	if err != nil || !up.Completed {
		t.Fatalf("complete path: %+v, %v", up, err)
	}

	tasks, err := f.q.GetUserPathTasks(ctx, db.GetUserPathTasksParams{PathID: p.ID, UserID: f.owner})
	if err != nil || len(tasks) != 2 {
		t.Fatalf("GetUserPathTasks: %d, %v", len(tasks), err)
	}
	paths, err := f.q.GetUserPathsByUser(ctx, f.owner)
	if err != nil || len(paths) != 1 {
		t.Fatalf("GetUserPathsByUser: %d, %v", len(paths), err)
	}

	if n, err := f.q.DeleteUserPathTask(ctx, db.DeleteUserPathTaskParams{ID: t2.ID, UserID: f.other}); err != nil || n != 0 {
		t.Fatalf("non-owner delete task: %d, %v", n, err)
	}
	if n, err := f.q.DeleteUserPathTask(ctx, db.DeleteUserPathTaskParams{ID: t2.ID, UserID: f.owner}); err != nil || n != 1 {
		t.Fatalf("delete task: %d, %v", n, err)
	}

	// Deleting the path cascades to its tasks.
	if n, err := f.q.DeleteUserPath(ctx, db.DeleteUserPathParams{ID: p.ID, UserID: f.owner}); err != nil || n != 1 {
		t.Fatalf("DeleteUserPath: %d, %v", n, err)
	}
	var left int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM user_path_tasks WHERE path_id = $1`, p.ID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("tasks after cascade: %d, %v", left, err)
	}
}
