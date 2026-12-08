package seeds

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTasksSeededOncePerConcept(t *testing.T) {
	pool := newTestPool(t)
	res := seedFixture(t, pool, "tasked")
	if got := res.Tables[tableTasks].Inserted; got != 1 {
		t.Fatalf("tasks inserted = %d, want 1", got)
	}
	var code, taskType string
	var conceptCode string
	err := pool.QueryRow(context.Background(), `SELECT t.code, t.task_type, c.code
		FROM concept_tasks t JOIN programming_concepts c ON c.id = t.concept_id`).Scan(&code, &taskType, &conceptCode)
	if err != nil {
		t.Fatalf("read task: %v", err)
	}
	if code != "prog.fundamentals.routines.task" || taskType != "code-writing" || conceptCode != "prog.fundamentals.routines" {
		t.Fatalf("task = %q %q %q", code, taskType, conceptCode)
	}
	var mc int
	if err := pool.QueryRow(context.Background(), `SELECT jsonb_array_length(multiple_choice) FROM concept_tasks`).Scan(&mc); err != nil || mc != 1 {
		t.Fatalf("multiple_choice length = %d, err %v", mc, err)
	}
}

// A repeated seed neither duplicates tasks nor changes their ids, and a user
// assignment keeps pointing at the same task.
func TestTasksStableAcrossReseed(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "tasked")
	before := snapshotDB(t, pool)
	var taskID int64
	if err := pool.QueryRow(context.Background(), `SELECT id FROM concept_tasks`).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	res := seedFixture(t, pool, "tasked")
	if tr := res.Tables[tableTasks]; tr.Inserted != 0 || tr.Updated != 0 || tr.Deleted != 0 {
		t.Errorf("second run changed tasks: %+v", tr)
	}
	requireSnapshotEqual(t, pool, before)
	if got := countRows(t, pool, tableTasks); got != 1 {
		t.Errorf("task rows = %d, want 1", got)
	}
}

func TestTaskChangeUpdatesInPlace(t *testing.T) {
	pool := newTestPool(t)
	root := copyFixture(t, "tasked")
	seedRoot(t, pool, root)
	var id int64
	if err := pool.QueryRow(context.Background(), `SELECT id FROM concept_tasks`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "programming", "basic", "routines", "task.json")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(data), `"estimated_minutes": 10`, `"estimated_minutes": 25`, 1)
	if err := os.WriteFile(file, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	res := seedRoot(t, pool, root)
	if tr := res.Tables[tableTasks]; tr.Updated != 1 || tr.Inserted != 0 {
		t.Fatalf("tasks result = %+v, want one update", tr)
	}
	var id2 int64
	var minutes int
	if err := pool.QueryRow(context.Background(), `SELECT id, estimated_minutes FROM concept_tasks`).Scan(&id2, &minutes); err != nil {
		t.Fatal(err)
	}
	if id2 != id || minutes != 25 {
		t.Fatalf("task id %d -> %d, minutes %d", id, id2, minutes)
	}
}

func TestRemovedTaskKeepsAssignment(t *testing.T) {
	pool := newTestPool(t)
	root := copyFixture(t, "tasked")
	seedRoot(t, pool, root)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ('A', 'B', 'a@example.com', 'x') RETURNING id::text`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO skills (name) VALUES ('Go')`); err != nil {
		t.Fatal(err)
	}
	var pathID int64
	if err := pool.QueryRow(ctx, `INSERT INTO user_path (user_id, skill_id) SELECT $1::uuid, id FROM skills RETURNING id`, userID).Scan(&pathID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_path_tasks (path_id, concept_id, task_id, completed, sequence)
		SELECT $1, concept_id, id, TRUE, 1 FROM concept_tasks`, pathID); err != nil {
		t.Fatalf("assign: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "programming", "basic", "routines", "task.json")); err != nil {
		t.Fatal(err)
	}
	res := seedRoot(t, pool, root)
	if res.Tables[tableTasks].Deleted != 1 {
		t.Fatalf("tasks result = %+v, want one delete", res.Tables[tableTasks])
	}
	var taskID *int64
	var completed bool
	if err := pool.QueryRow(ctx, `SELECT task_id, completed FROM user_path_tasks`).Scan(&taskID, &completed); err != nil {
		t.Fatal(err)
	}
	if taskID != nil || !completed {
		t.Fatalf("assignment after removal: task_id=%v completed=%v, want NULL and true", taskID, completed)
	}
}

func TestInvalidTaskStopsSeed(t *testing.T) {
	pool := newTestPool(t)
	root := copyFixture(t, "tasked")
	file := filepath.Join(root, "programming", "basic", "routines", "task.json")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(data), `"concept_id": "prog.fundamentals.routines",`, `"concept_id": "prog.fundamentals.other",`, 1)
	if err := os.WriteFile(file, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = Run(context.Background(), pool, Options{Root: filepath.Join(root, "programming"), LangDir: filepath.Join("testdata", "catalogue", "lang")})
	if err == nil || !strings.Contains(err.Error(), "concept_id") {
		t.Fatalf("want a concept_id error, got %v", err)
	}
	if got := countRows(t, pool, tableConcepts); got != 0 {
		t.Fatalf("concepts rows = %d after a failed load, want 0", got)
	}
}

// copyFixture copies testdata/<name> into a temp directory so a test can edit it.
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dst := t.TempDir()
	src := filepath.Join("testdata", name)
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatalf("copy fixture: %v", err)
	}
	return dst
}

// seedRoot seeds the fixture copy at root (a copyFixture result).
func seedRoot(t *testing.T, pool *pgxpool.Pool, root string) Result {
	t.Helper()
	res, err := Run(context.Background(), pool, Options{
		Root:    filepath.Join(root, "programming"),
		LangDir: filepath.Join("testdata", "catalogue", "lang"),
	})
	if err != nil {
		t.Fatalf("seed %s: %v", root, err)
	}
	return res
}
