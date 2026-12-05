// Package testdb provides a database helper for skills integration tests.
package testdb

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const migrationFile = "000001_create_skills_table.up.sql"

// New returns a pool connected to TEST_DATABASE_URL (falling back to
// DATABASE_URL) with the skills schema freshly applied. The test is skipped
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
	// testdb.go lives in features/skills/internal/testdb.
	path := filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations", migrationFile)
	upSQL, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("testdb: read migration: %v", err)
	}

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
		_, err := pool.Exec(ctx, "DROP TABLE IF EXISTS skills; DROP FUNCTION IF EXISTS set_updated_at();")
		return err
	}
	if err := reset(); err != nil {
		pool.Close()
		t.Fatalf("testdb: reset schema: %v", err)
	}
	if _, err := pool.Exec(ctx, string(upSQL)); err != nil {
		pool.Close()
		t.Fatalf("testdb: apply migration: %v", err)
	}

	t.Cleanup(func() {
		if err := reset(); err != nil {
			t.Errorf("testdb: cleanup: %v", err)
		}
		pool.Close()
	})
	return pool
}
