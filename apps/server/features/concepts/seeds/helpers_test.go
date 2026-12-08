package seeds

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Shared helpers for the seeder integration and property tests.
//
// Fixture catalogues live in testdata/<name>/programming. All of them share
// the language registry in testdata/catalogue/lang.

// seededTables lists every table the seeder writes, children before parents.
var seededTables = []string{
	tableMappings, tableConceptTags, tableRelated, tablePrereqs,
	tableObjectives, tableTags, tableSnippets, tableTasks, tableConcepts, tableConstructs,
}

// fixtureOptions returns Options for the fixture catalogue testdata/<name>.
func fixtureOptions(name string) Options {
	return Options{
		Root:    filepath.Join("testdata", name, "programming"),
		LangDir: filepath.Join("testdata", "catalogue", "lang"),
	}
}

// seedFixture seeds the fixture catalogue name and fails the test on error.
func seedFixture(t *testing.T, pool *pgxpool.Pool, name string) Result {
	t.Helper()
	res, err := Run(context.Background(), pool, fixtureOptions(name))
	if err != nil {
		t.Fatalf("seed fixture %q: %v", name, err)
	}
	return res
}

// dbSnapshot is the full content of every seeded table, one text value per
// row, sorted. It includes IDs and timestamps, so equal snapshots mean no row
// was inserted, updated or deleted.
type dbSnapshot map[string][]string

// snapshotDB reads every seeded table.
func snapshotDB(t propT, pool *pgxpool.Pool) dbSnapshot {
	t.Helper()
	snap := make(dbSnapshot, len(seededTables))
	for _, table := range seededTables {
		snap[table] = queryStrings(t, pool, "SELECT x::text FROM "+table+" x ORDER BY 1")
	}
	return snap
}

// requireSnapshotEqual fails the test when the database differs from want.
func requireSnapshotEqual(t *testing.T, pool *pgxpool.Pool, want dbSnapshot) {
	t.Helper()
	got := snapshotDB(t, pool)
	for _, table := range seededTables {
		if !reflect.DeepEqual(got[table], want[table]) {
			t.Errorf("table %s changed:\n got  %q\n want %q", table, got[table], want[table])
		}
	}
}

// queryStrings runs a query that returns one text column and collects it. The
// query is a constant from the calling test, never user input.
func queryStrings(t propT, pool *pgxpool.Pool, query string, args ...any) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("scan %q: %v", query, err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows %q: %v", query, err)
	}
	return out
}

// newTestPool returns a pool with a fresh schema. It is a named alias so
// property tests read the same as the integration tests.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.New(t)
}
