package seeds

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

var fixtureOpts = Options{Root: "testdata/catalogue/programming"}

func countRows(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	// table is a constant from this test, never user input.
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestRunEndToEnd(t *testing.T) {
	pool := testdb.New(t)

	res, err := Run(context.Background(), pool, fixtureOpts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := map[string]int{
		tableConstructs: 2, tableConcepts: 1, tableTags: 1, tableObjectives: 1, tableMappings: 1,
	}
	for table, n := range want {
		if got := res.Tables[table].Inserted; got != n {
			t.Errorf("%s inserted = %d, want %d", table, got, n)
		}
		if got := countRows(t, pool, table); got != n {
			t.Errorf("%s rows = %d, want %d", table, got, n)
		}
	}

	res, err = Run(context.Background(), pool, fixtureOpts)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if ins, upd, del := total(res); ins+upd+del != 0 {
		t.Errorf("second run: inserted=%d updated=%d deleted=%d, want all 0", ins, upd, del)
	}
}

func TestRunCancelledContextLeavesDBUnchanged(t *testing.T) {
	pool := testdb.New(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Run(ctx, pool, fixtureOpts)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	for _, table := range []string{tableConstructs, tableConcepts, tableTags, tableObjectives, tableMappings} {
		if n := countRows(t, pool, table); n != 0 {
			t.Errorf("%s rows = %d, want 0", table, n)
		}
	}
}

func TestRunEmptyRoot(t *testing.T) {
	pool := testdb.New(t)
	_, err := Run(context.Background(), pool, Options{Root: t.TempDir()})
	if !errors.Is(err, ErrEmptyCatalogue) {
		t.Fatalf("Run error = %v, want ErrEmptyCatalogue", err)
	}
}
