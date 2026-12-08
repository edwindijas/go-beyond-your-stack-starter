package skills_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/testdb"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func readMigration(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

func insert(ctx context.Context, pool *pgxpool.Pool, name string, parent any) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx, "INSERT INTO skills (name, parent_id) VALUES ($1, $2) RETURNING id", name, parent).Scan(&id)
	return id, err
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected PgError %s, got %v", code, err)
	}
	if pgErr.Code != code {
		t.Fatalf("expected SQLSTATE %s, got %s (%s)", code, pgErr.Code, pgErr.Message)
	}
}

func tableExists(ctx context.Context, t *testing.T, pool *pgxpool.Pool) bool {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('skills') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestMigrationUpDownUp(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	up := readMigration(t, "000001_create_skills_table.up.sql") + readMigration(t, "000002_skills_unique_name.up.sql")
	// testdb applies every migration, so objects from migrations 4-14 (some
	// reference skills) must be dropped, newest first, before 2 and 1.
	down := readMigration(t, "000020_create_task_submissions.down.sql") +
		readMigration(t, "000019_create_concept_snippets.down.sql") +
		readMigration(t, "000017_create_concept_tasks.down.sql") +
		readMigration(t, "000014_create_user_path_tasks.down.sql") +
		readMigration(t, "000013_create_user_path.down.sql") +
		readMigration(t, "000011_create_user_skills.down.sql") +
		readMigration(t, "000010_create_auth_tokens.down.sql") +
		readMigration(t, "000009_create_users.down.sql") +
		readMigration(t, "000008_constructs_and_mapping_fks.down.sql") +
		readMigration(t, "000007_create_skill_similarity_mappings.down.sql") +
		readMigration(t, "000006_create_tags.down.sql") +
		readMigration(t, "000005_create_concept_relations.down.sql") +
		readMigration(t, "000004_create_programming_concepts.down.sql") +
		readMigration(t, "000002_skills_unique_name.down.sql") +
		readMigration(t, "000001_create_skills_table.down.sql")

	if !tableExists(ctx, t, pool) {
		t.Fatal("skills table missing after up")
	}
	if _, err := pool.Exec(ctx, down); err != nil {
		t.Fatalf("down: %v", err)
	}
	if tableExists(ctx, t, pool) {
		t.Fatal("skills table still present after down")
	}
	if _, err := pool.Exec(ctx, up); err != nil {
		t.Fatalf("second up: %v", err)
	}
	if !tableExists(ctx, t, pool) {
		t.Fatal("skills table missing after second up")
	}
}

func TestUpdateChangesUpdatedAtOnly(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	id, err := insert(ctx, pool, "Go", nil)
	if err != nil {
		t.Fatal(err)
	}
	var created0, updated0 time.Time
	if err := pool.QueryRow(ctx, "SELECT created_at, updated_at FROM skills WHERE id=$1", id).Scan(&created0, &updated0); err != nil {
		t.Fatal(err)
	}
	// now() is transaction start time; a separate statement gets a later value.
	time.Sleep(20 * time.Millisecond)
	if _, err := pool.Exec(ctx, "UPDATE skills SET name='Golang' WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}
	var created1, updated1 time.Time
	if err := pool.QueryRow(ctx, "SELECT created_at, updated_at FROM skills WHERE id=$1", id).Scan(&created1, &updated1); err != nil {
		t.Fatal(err)
	}
	if !created1.Equal(created0) {
		t.Errorf("created_at changed: %v -> %v", created0, created1)
	}
	if !updated1.After(updated0) {
		t.Errorf("updated_at not advanced: %v -> %v", updated0, updated1)
	}
}

func TestConstraints(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	root, err := insert(ctx, pool, "Languages", nil)
	if err != nil {
		t.Fatal(err)
	}
	child, err := insert(ctx, pool, "Go", root)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("blank name rejected", func(t *testing.T) {
		for _, n := range []string{"", "   ", "\t", "\n", " \t\r\n "} {
			_, err := insert(ctx, pool, n, nil)
			requireCode(t, err, "23514")
		}
	})
	t.Run("self parent rejected", func(t *testing.T) {
		_, err := pool.Exec(ctx, "UPDATE skills SET parent_id=id WHERE id=$1", child)
		requireCode(t, err, "23514")
	})
	t.Run("duplicate name under same parent rejected", func(t *testing.T) {
		_, err := insert(ctx, pool, "Go", root)
		requireCode(t, err, "23505")
	})
	t.Run("duplicate root rejected", func(t *testing.T) {
		_, err := insert(ctx, pool, "Languages", nil)
		requireCode(t, err, "23505")
	})
	t.Run("restricted parent delete rejected", func(t *testing.T) {
		_, err := pool.Exec(ctx, "DELETE FROM skills WHERE id=$1", root)
		requireCode(t, err, "23001") // restrict_violation
	})
	t.Run("same name under different parents rejected", func(t *testing.T) {
		other, err := insert(ctx, pool, "Tools", nil)
		if err != nil {
			t.Fatal(err)
		}
		_, err = insert(ctx, pool, "Go", other)
		requireCode(t, err, "23505")
		// A root name is also taken when used under a parent.
		_, err = insert(ctx, pool, "Languages", other)
		requireCode(t, err, "23505")
	})
}
