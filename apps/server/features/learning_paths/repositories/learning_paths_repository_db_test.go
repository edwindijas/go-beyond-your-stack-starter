package repositories_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// tb is the subset of testing.TB shared by *testing.T and *rapid.T.
type tb interface {
	Helper()
	Fatalf(format string, args ...any)
}

// Slugs of the seeded concepts (testdata/seed.sql), in learning order, then the
// concept that has no task.
var (
	learningOrder = []string{"basic-early", "basic-late", "intermediate-one", "advanced-one"}
	untasked      = "no-task"
)

type fixture struct {
	pool     *pgxpool.Pool
	repo     repositories.Repository
	skillID  int64
	concepts map[string]int64 // slug -> concept id
}

// setup applies the schema, loads testdata/seed.sql and returns the fixture.
func setup(t *testing.T) fixture {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	seed, err := os.ReadFile("testdata/seed.sql")
	if err != nil {
		t.Fatalf("read seed: %v", err)
	}
	if _, err := pool.Exec(ctx, string(seed)); err != nil {
		t.Fatalf("apply seed: %v", err)
	}
	f := fixture{pool: pool, repo: repositories.New(pool), concepts: map[string]int64{}}
	if err := pool.QueryRow(ctx, `SELECT id FROM skills WHERE name = 'Go'`).Scan(&f.skillID); err != nil {
		t.Fatalf("seed skill: %v", err)
	}
	rows, err := pool.Query(ctx, `SELECT slug, id FROM programming_concepts`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var slug string
		var id int64
		if err := rows.Scan(&slug, &id); err != nil {
			t.Fatal(err)
		}
		f.concepts[slug] = id
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f fixture) newUser(t tb) string {
	t.Helper()
	var id string
	err := f.pool.QueryRow(context.Background(), `INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ('A', 'B', gen_random_uuid()::text || '@example.com', 'x') RETURNING id::text`).Scan(&id)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

// ids returns the concept ids of the slugs, in the given order.
func (f fixture) ids(slugs ...string) []int64 {
	out := make([]int64, 0, len(slugs))
	for _, s := range slugs {
		out = append(out, f.concepts[s])
	}
	return out
}

func (f fixture) count(t tb, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func (f fixture) startAll(t tb, userID string) repositories.StartedPath {
	t.Helper()
	p, err := f.repo.StartPath(context.Background(), userID, f.skillID, f.ids(append(append([]string{}, learningOrder...), untasked)...))
	if err != nil {
		t.Fatalf("StartPath: %v", err)
	}
	return p
}

type startResult struct {
	p   repositories.StartedPath
	err error
}

// startConcurrently runs n StartPath calls for the same user and skill at once.
func (f fixture) startConcurrently(n int, userID string, conceptIDs []int64) []startResult {
	results := make([]startResult, n)
	var ready, done sync.WaitGroup
	gate := make(chan struct{})
	ready.Add(n)
	done.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer done.Done()
			ready.Done()
			<-gate
			p, err := f.repo.StartPath(context.Background(), userID, f.skillID, conceptIDs)
			results[i] = startResult{p, err}
		}()
	}
	ready.Wait()
	close(gate)
	done.Wait()
	return results
}

// Property 9: Start idempotence (database level).
// Validates: Requirements 4.4, 4.5
func TestProperty9StartIdempotenceUnderConcurrentStarts(t *testing.T) {
	f := setup(t)
	all := append(append([]string{}, learningOrder...), untasked)
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(2, 8).Draw(rt, "concurrent starts")
		picked := rapid.SliceOfNDistinct(rapid.SampledFrom(all), 1, len(all), func(s string) string { return s }).Draw(rt, "concepts")
		wantTasks := 0
		for _, s := range picked {
			if s != untasked {
				wantTasks++
			}
		}
		if wantTasks == 0 {
			rt.Skip("only the concept without a task: StartPath returns ErrNoTasks")
		}
		user := f.newUser(rt)
		results := f.startConcurrently(n, user, f.ids(picked...))

		created := 0
		for _, r := range results {
			if r.err != nil {
				rt.Fatalf("StartPath: %v", r.err)
			}
			if r.p.Created {
				created++
			}
			if r.p.ID != results[0].p.ID {
				rt.Fatalf("path ids differ: %d vs %d", r.p.ID, results[0].p.ID)
			}
			if r.p.TaskCount != int64(wantTasks) {
				rt.Fatalf("TaskCount = %d, want %d", r.p.TaskCount, wantTasks)
			}
		}
		if created != 1 {
			rt.Fatalf("%d calls reported created, want exactly 1", created)
		}
		if got := f.count(rt, `SELECT count(*) FROM user_path WHERE user_id = $1::uuid AND skill_id = $2`, user, f.skillID); got != 1 {
			rt.Fatalf("user_path rows = %d, want 1", got)
		}
		if got := f.count(rt, `SELECT count(*) FROM user_path_tasks WHERE path_id = $1`, results[0].p.ID); got != wantTasks {
			rt.Fatalf("task rows = %d, want %d (unchanged by later calls)", got, wantTasks)
		}

		// A later call with a different gap reports created false and changes nothing.
		again, err := f.repo.StartPath(context.Background(), user, f.skillID, f.ids(all...))
		if err != nil || again.Created || again.ID != results[0].p.ID || again.TaskCount != int64(wantTasks) {
			rt.Fatalf("repeat start = %+v, %v", again, err)
		}
		if got := f.count(rt, `SELECT count(*) FROM user_path_tasks WHERE path_id = $1`, results[0].p.ID); got != wantTasks {
			rt.Fatalf("repeat start changed task rows to %d, want %d", got, wantTasks)
		}
	})
}

func TestStartPathRollsBackOnFailure(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)

	_, err := f.repo.StartPath(ctx, user, f.skillID+1000, f.ids(learningOrder...))
	if !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("unknown skill: want ErrSkillNotFound, got %v", err)
	}
	if n := f.count(t, `SELECT count(*) FROM user_path`); n != 0 {
		t.Fatalf("user_path rows = %d, want 0 after a failed start", n)
	}
	if n := f.count(t, `SELECT count(*) FROM user_path_tasks`); n != 0 {
		t.Fatalf("user_path_tasks rows = %d, want 0 after a failed start", n)
	}

	// No task to assign fails after the path row was inserted; that row is rolled back.
	for _, ids := range [][]int64{nil, f.ids(untasked)} {
		if _, err := f.repo.StartPath(ctx, user, f.skillID, ids); !errors.Is(err, repositories.ErrNoTasks) {
			t.Fatalf("no tasks (%v): want ErrNoTasks, got %v", ids, err)
		}
		if n := f.count(t, `SELECT count(*) FROM user_path`); n != 0 {
			t.Fatalf("user_path rows = %d, want 0 after ErrNoTasks", n)
		}
	}

	// The failed transaction released its lock and connection: a valid start works.
	p, err := f.repo.StartPath(ctx, user, f.skillID, f.ids(learningOrder...))
	if err != nil || !p.Created || p.TaskCount != 4 {
		t.Fatalf("start after failure = %+v, %v", p, err)
	}

	// A malformed user id fails before anything is written.
	if _, err := f.repo.StartPath(ctx, "not-a-uuid", f.skillID, nil); err == nil {
		t.Fatal("malformed user id: want an error")
	}
	if n := f.count(t, `SELECT count(*) FROM user_path`); n != 1 {
		t.Fatalf("user_path rows = %d, want 1", n)
	}
}

func TestSetTaskCompletedRollsBackOnFailure(t *testing.T) {
	f := setup(t)
	user := f.newUser(t)
	p := f.startAll(t, user)
	tasks := mustTasks(t, f, user, p.ID)

	// A cancelled context fails the transaction and changes nothing.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, tasks[0].ID, true); err == nil {
		t.Fatal("cancelled context: want an error")
	}
	// An unknown task rolls back too.
	if err := f.repo.SetTaskCompleted(context.Background(), user, p.ID, tasks[0].ID+100000, true); !errors.Is(err, repositories.ErrTaskNotFound) {
		t.Fatalf("unknown task: want ErrTaskNotFound, got %v", err)
	}
	for _, r := range mustTasks(t, f, user, p.ID) {
		if r.Completed || r.CompletedAt != nil {
			t.Fatalf("task %d changed by a failed call: %+v", r.ID, r)
		}
	}
	got, err := f.repo.GetPath(context.Background(), user, p.ID)
	if err != nil || got.Completed {
		t.Fatalf("path after failed calls = %+v, %v", got, err)
	}
}

func mustTasks(t tb, f fixture, user string, pathID int64) []repositories.TaskRow {
	t.Helper()
	rows, err := f.repo.ListPathTasks(context.Background(), user, pathID)
	if err != nil {
		t.Fatalf("ListPathTasks: %v", err)
	}
	return rows
}

func TestPathTasksFollowLearningOrder(t *testing.T) {
	f := setup(t)
	user := f.newUser(t)
	// Concept ids are passed in a different order than the learning order.
	p, err := f.repo.StartPath(context.Background(), user, f.skillID,
		f.ids("advanced-one", "basic-late", untasked, "intermediate-one", "basic-early"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Created || p.TaskCount != 4 {
		t.Fatalf("start = %+v, want created with 4 tasks (the concept without a task adds none)", p)
	}
	rows := mustTasks(t, f, user, p.ID)
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want 4", len(rows))
	}
	for i, r := range rows {
		if r.ConceptID != f.concepts[learningOrder[i]] || r.Sequence != i+1 || r.PathID != p.ID {
			t.Errorf("row %d = concept %d seq %d, want concept %s (%d) seq %d", i, r.ConceptID, r.Sequence, learningOrder[i], f.concepts[learningOrder[i]], i+1)
		}
		if r.TaskID == nil || r.TaskTitle == nil || *r.TaskTitle != "Practise "+learningOrder[i] || r.Completed || r.CompletedAt != nil {
			t.Errorf("row %d task fields = %+v", i, r)
		}
		if r.ConceptName != learningOrder[i] || r.ConceptLevel == "" || r.ExpectedOutcome == nil || r.EstimatedMinutes == nil {
			t.Errorf("row %d joined fields = %+v", i, r)
		}
	}
}

func TestTaskWithoutDefinitionHasNullFields(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	p := f.startAll(t, user)
	if _, err := f.pool.Exec(ctx, `DELETE FROM user_path_tasks WHERE path_id = $1`, p.ID); err != nil {
		t.Fatal(err)
	}
	if rows := mustTasks(t, f, user, p.ID); rows == nil || len(rows) != 0 {
		t.Fatalf("path without tasks: want an empty non-nil slice, got %#v", rows)
	}
	// A legacy row has no task_id.
	if _, err := f.pool.Exec(ctx, `INSERT INTO user_path_tasks (path_id, concept_id, sequence) VALUES ($1, $2, 1)`,
		p.ID, f.concepts["basic-early"]); err != nil {
		t.Fatal(err)
	}
	rows := mustTasks(t, f, user, p.ID)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	r := rows[0]
	if r.TaskID != nil || r.TaskTitle != nil || r.TaskType != nil || r.TaskDifficulty != nil ||
		r.TaskDescription != nil || r.ExpectedOutcome != nil || r.EstimatedMinutes != nil {
		t.Fatalf("task definition fields must be nil, got %+v", r)
	}
	if r.ConceptName != "basic-early" || r.ConceptLevel != "basic" || r.ConceptCategory != "core" {
		t.Fatalf("concept fields must still be set, got %+v", r)
	}

	// A task removed from the catalogue keeps the assignment and its flag.
	p2 := f.startAll(t, f.newUser(t))
	if _, err := f.pool.Exec(ctx, `UPDATE user_path_tasks SET completed = TRUE, completed_at = now() WHERE path_id = $1 AND sequence = 1`, p2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `DELETE FROM concept_tasks WHERE concept_id = $1`, f.concepts["basic-early"]); err != nil {
		t.Fatal(err)
	}
	var owner string
	if err := f.pool.QueryRow(ctx, `SELECT user_id::text FROM user_path WHERE id = $1`, p2.ID).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	after := mustTasks(t, f, owner, p2.ID)
	if len(after) != 4 || after[0].TaskID != nil || after[0].TaskTitle != nil || !after[0].Completed || after[0].CompletedAt == nil {
		t.Fatalf("removed definition: first row = %+v (len %d)", after[0], len(after))
	}
}

func TestCompletedAtBehaviour(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	p := f.startAll(t, user)
	id := mustTasks(t, f, user, p.ID)[0].ID
	first := func() repositories.TaskRow { return mustTasks(t, f, user, p.ID)[0] }

	before := time.Now().Add(-time.Minute)
	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, id, true); err != nil {
		t.Fatal(err)
	}
	r := first()
	if !r.Completed || r.CompletedAt == nil || r.CompletedAt.Before(before) {
		t.Fatalf("after completing: %+v", r)
	}
	stamp := *r.CompletedAt

	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, id, true); err != nil {
		t.Fatal(err)
	}
	if r := first(); r.CompletedAt == nil || !r.CompletedAt.Equal(stamp) {
		t.Fatalf("re-completing changed completed_at from %v to %v", stamp, r.CompletedAt)
	}

	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, id, false); err != nil {
		t.Fatal(err)
	}
	if r := first(); r.Completed || r.CompletedAt != nil {
		t.Fatalf("after uncompleting: %+v", r)
	}
	// Uncompleting an open task is a no-op, not an error.
	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, id, false); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, id, true); err != nil {
		t.Fatal(err)
	}
	if r := first(); r.CompletedAt == nil || r.CompletedAt.Before(stamp) {
		t.Fatalf("completing again after reopen: %+v (previous %v)", r, stamp)
	}
}

func TestPathCompletedFollowsTasks(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	user := f.newUser(t)
	p := f.startAll(t, user)
	tasks := mustTasks(t, f, user, p.ID)
	for i, r := range tasks {
		if err := f.repo.SetTaskCompleted(ctx, user, p.ID, r.ID, true); err != nil {
			t.Fatal(err)
		}
		got, err := f.repo.GetPath(ctx, user, p.ID)
		if err != nil || got.Completed != (i == len(tasks)-1) {
			t.Fatalf("after %d tasks: path completed = %v, %v", i+1, got.Completed, err)
		}
	}
	if err := f.repo.SetTaskCompleted(ctx, user, p.ID, tasks[1].ID, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.repo.GetPath(ctx, user, p.ID); got.Completed {
		t.Fatal("reopening a task must reopen the path")
	}
}

// Property 10: Completion invariants (database level).
// Validates: Requirements 7.2, 7.3, 7.4, 7.5
func TestProperty10CompletionInvariants(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	type op struct {
		Index    int
		Complete bool
	}
	opGen := rapid.Custom(func(rt *rapid.T) op {
		return op{Index: rapid.IntRange(0, len(learningOrder)-1).Draw(rt, "task"), Complete: rapid.Bool().Draw(rt, "complete")}
	})
	rapid.Check(t, func(rt *rapid.T) {
		ops := rapid.SliceOfN(opGen, 1, 25).Draw(rt, "ops")
		user := f.newUser(rt)
		p := f.startAll(rt, user)
		tasks := mustTasks(rt, f, user, p.ID)
		model := make([]bool, len(tasks))
		stamps := make([]*time.Time, len(tasks))

		for _, o := range ops {
			if err := f.repo.SetTaskCompleted(ctx, user, p.ID, tasks[o.Index].ID, o.Complete); err != nil {
				rt.Fatalf("SetTaskCompleted: %v", err)
			}
			wasDone := model[o.Index]
			model[o.Index] = o.Complete

			rows := mustTasks(rt, f, user, p.ID)
			all := true
			for i, r := range rows {
				if r.Completed != model[i] {
					rt.Fatalf("task %d completed = %v, want %v", i, r.Completed, model[i])
				}
				if (r.CompletedAt != nil) != r.Completed {
					rt.Fatalf("task %d: completed %v but completed_at %v", i, r.Completed, r.CompletedAt)
				}
				if i == o.Index && wasDone && o.Complete && !r.CompletedAt.Equal(*stamps[i]) {
					rt.Fatalf("task %d: re-completing changed completed_at %v -> %v", i, stamps[i], r.CompletedAt)
				}
				stamps[i] = r.CompletedAt
				all = all && r.Completed
			}
			path, err := f.repo.GetPath(ctx, user, p.ID)
			if err != nil || path.Completed != all {
				rt.Fatalf("path completed = %v (err %v), want %v", path.Completed, err, all)
			}
		}
	})
}

func TestOwnershipScoping(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	alice, bob := f.newUser(t), f.newUser(t)
	pa := f.startAll(t, alice)
	if got, ok, err := f.repo.FindPathBySkill(ctx, bob, f.skillID); err != nil || ok {
		t.Fatalf("FindPathBySkill for another user = %+v, %v, %v", got, ok, err)
	}
	pb := f.startAll(t, bob)
	if !pb.Created || pb.ID == pa.ID {
		t.Fatalf("each user gets their own path: alice %d, bob %+v", pa.ID, pb)
	}
	got, ok, err := f.repo.FindPathBySkill(ctx, alice, f.skillID)
	if err != nil || !ok || got.ID != pa.ID {
		t.Fatalf("FindPathBySkill = %+v, %v, %v", got, ok, err)
	}

	if _, err := f.repo.GetPath(ctx, bob, pa.ID); !errors.Is(err, repositories.ErrPathNotFound) {
		t.Fatalf("GetPath of another user's path: want ErrPathNotFound, got %v", err)
	}
	if _, err := f.repo.GetPath(ctx, alice, pa.ID+100000); !errors.Is(err, repositories.ErrPathNotFound) {
		t.Fatalf("GetPath of a missing path: want ErrPathNotFound, got %v", err)
	}
	if _, err := f.repo.ListPathTasks(ctx, bob, pa.ID); !errors.Is(err, repositories.ErrPathNotFound) {
		t.Fatalf("ListPathTasks of another user's path: want ErrPathNotFound, got %v", err)
	}

	alices, bobs := mustTasks(t, f, alice, pa.ID), mustTasks(t, f, bob, pb.ID)
	// Wrong user, and a task id from another user's path, both look like a missing task.
	for name, c := range map[string]struct {
		user         string
		path, taskID int64
	}{
		"other user":           {bob, pa.ID, alices[0].ID},
		"task of other path":   {alice, pa.ID, bobs[0].ID},
		"other user, own task": {bob, pa.ID, bobs[0].ID},
		"missing task":         {alice, pa.ID, alices[0].ID + 100000},
	} {
		if err := f.repo.SetTaskCompleted(ctx, c.user, c.path, c.taskID, true); !errors.Is(err, repositories.ErrTaskNotFound) {
			t.Errorf("%s: want ErrTaskNotFound, got %v", name, err)
		}
	}
	for _, r := range append(mustTasks(t, f, alice, pa.ID), mustTasks(t, f, bob, pb.ID)...) {
		if r.Completed || r.CompletedAt != nil {
			t.Errorf("task %d changed by a rejected call: %+v", r.ID, r)
		}
	}

	// Another user's paths never appear in a listing.
	list, err := f.repo.ListUserPaths(ctx, alice)
	if err != nil || len(list) != 1 || list[0].ID != pa.ID {
		t.Fatalf("ListUserPaths = %+v, %v", list, err)
	}
}
