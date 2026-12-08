// Package testdb provides a database helper for learning_paths integration tests.
package testdb

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// migrationsGlob matches the up migrations, applied in lexical (version) order.
const migrationsGlob = "*.up.sql"

// New returns a pool connected to TEST_DATABASE_URL (falling back to
// DATABASE_URL) with the full schema freshly applied. The test is skipped
// when neither variable is set. The schema is dropped again on cleanup.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		t.Skip("skipping integration test: neither TEST_DATABASE_URL nor DATABASE_URL is set")
	}

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("testdb: cannot determine source file location")
	}
	// testdb.go lives in features/learning_paths/internal/testdb; migrations live in
	// apps/server/migrations.
	dir := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "..", "migrations")
	files, err := filepath.Glob(filepath.Join(dir, migrationsGlob))
	if err != nil || len(files) == 0 {
		t.Fatalf("testdb: no migrations found in %s: %v", dir, err)
	}
	sort.Strings(files)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("testdb: connect: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("testdb: ping: %v", err)
	}

	reset := func() error {
		// Tables first (children before parents), then types, then the
		// function the table triggers depend on.
		const resetSQL = `
DROP TABLE IF EXISTS task_submissions;
DROP TABLE IF EXISTS user_path_tasks;
DROP TABLE IF EXISTS concept_snippets;
DROP TABLE IF EXISTS concept_tasks;
DROP TABLE IF EXISTS user_path;
DROP TABLE IF EXISTS user_skills;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS proficiency_level;
DROP TABLE IF EXISTS skill_similarity_mappings;
DROP TABLE IF EXISTS constructs;
DROP TABLE IF EXISTS concept_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS concept_learning_objectives;
DROP TABLE IF EXISTS concept_related_concepts;
DROP TABLE IF EXISTS concept_prerequisites;
DROP TABLE IF EXISTS programming_concepts;
DROP TABLE IF EXISTS skills;
DROP TYPE IF EXISTS learning_action;
DROP TYPE IF EXISTS similarity_relationship;
DROP TYPE IF EXISTS concept_level;
DROP TYPE IF EXISTS skill_type;
DROP FUNCTION IF EXISTS set_updated_at();`
		_, err := pool.Exec(ctx, resetSQL)
		return err
	}
	if err := reset(); err != nil {
		pool.Close()
		t.Fatalf("testdb: reset schema: %v", err)
	}
	for _, f := range files {
		upSQL, err := os.ReadFile(f)
		if err != nil {
			pool.Close()
			t.Fatalf("testdb: read migration: %v", err)
		}
		if _, err := pool.Exec(ctx, string(upSQL)); err != nil {
			pool.Close()
			t.Fatalf("testdb: apply migration %s: %v", filepath.Base(f), err)
		}
	}

	t.Cleanup(func() {
		if err := reset(); err != nil {
			t.Errorf("testdb: cleanup: %v", err)
		}
		pool.Close()
	})
	return pool
}
