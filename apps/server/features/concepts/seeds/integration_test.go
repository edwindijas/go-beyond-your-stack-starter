package seeds

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

// Validates: Requirements 8.4, 8.5
func TestFirstSeedFixture(t *testing.T) {
	pool := newTestPool(t)

	res := seedFixture(t, pool, "rich")
	want := map[string]int{
		tableConstructs: 2, tableConcepts: 1, tableTags: 1, tableObjectives: 4,
		tableMappings: 2, tablePrereqs: 0, tableRelated: 0, tableConceptTags: 1,
	}
	for table, n := range want {
		if got := res.Tables[table].Inserted; got != n {
			t.Errorf("%s inserted = %d, want %d", table, got, n)
		}
		if got := countRows(t, pool, table); got != n {
			t.Errorf("%s rows = %d, want %d", table, got, n)
		}
		if tr := res.Tables[table]; tr.Updated != 0 || tr.Deleted != 0 {
			t.Errorf("%s updated=%d deleted=%d, want 0 on a first seed", table, tr.Updated, tr.Deleted)
		}
	}
}

// Validates: Requirements 8.1, 8.2
func TestDeliveredCatalogue(t *testing.T) {
	pool := newTestPool(t)
	opts := Options{Root: filepath.Join("..", "..", "..", "data", "programming")}

	entries, _ := catalogue.Load(opts.Root)
	if len(entries) == 0 {
		t.Fatalf("catalogue.Load(%s) returned no concepts", opts.Root)
	}

	if _, err := Run(context.Background(), pool, opts); err != nil {
		t.Fatalf("first seed of the delivered catalogue: %v", err)
	}
	if got := countRows(t, pool, tableConcepts); got != len(entries) {
		t.Errorf("concept rows = %d, want %d (catalogue.Load)", got, len(entries))
	}
	before := snapshotDB(t, pool)

	res, err := Run(context.Background(), pool, opts)
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	for table, tr := range res.Tables {
		if tr.Inserted != 0 || tr.Updated != 0 || tr.Deleted != 0 {
			t.Errorf("%s second run: inserted=%d updated=%d deleted=%d, want all 0",
				table, tr.Inserted, tr.Updated, tr.Deleted)
		}
	}
	requireSnapshotEqual(t, pool, before)
}

// Validates: Requirements 7.4
func TestEmptyMappingRow(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "rich")

	var (
		srcLang, tgtLang, srcCode, relationship, action string
		scores                                          [8]float64
	)
	err := pool.QueryRow(context.Background(), `
SELECT m.source_language, m.target_language, sc.code, m.relationship::text, m.learning_action::text,
       m.scores_purpose, m.scores_syntax, m.scores_semantics, m.scores_behaviour,
       m.scores_memory, m.scores_type_system, m.scores_runtime, m.overall_similarity
FROM skill_similarity_mappings m
JOIN constructs sc ON sc.id = m.source_construct_id
WHERE m.target_construct_id IS NULL`).Scan(
		&srcLang, &tgtLang, &srcCode, &relationship, &action,
		&scores[0], &scores[1], &scores[2], &scores[3], &scores[4], &scores[5], &scores[6], &scores[7],
	)
	if err != nil {
		t.Fatalf("read Empty_Mapping row: %v", err)
	}
	if srcLang != "python" || tgtLang != "go" || srcCode != "python.functions" {
		t.Errorf("got %s -> %s from %s, want python -> go from python.functions", srcLang, tgtLang, srcCode)
	}
	if relationship != "none" || action != "new" {
		t.Errorf("relationship=%s action=%s, want none and new", relationship, action)
	}
	if scores != [8]float64{} {
		t.Errorf("scores = %v, want all zero", scores)
	}
	if n := countRows(t, pool, tableMappings); n != 2 {
		t.Errorf("mapping rows = %d, want 2 (one normal, one empty)", n)
	}
}

// Validates: Requirements 8.4, 8.5
func TestObjectiveOrder(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "rich")

	got := queryStrings(t, pool, `SELECT objective FROM concept_learning_objectives ORDER BY position`)
	want := []string{
		"Use a routine to name a task.", "Apply routines to remove repetition.",
		"Compare routines with inline code.", "Explain why routine names matter.",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("objectives by position = %q, want file order %q", got, want)
	}
	positions := queryStrings(t, pool, `SELECT position::text FROM concept_learning_objectives ORDER BY position`)
	if !reflect.DeepEqual(positions, []string{"0", "1", "2", "3"}) {
		t.Errorf("positions = %q, want 0..3", positions)
	}
}

// Validates: Requirements 8.4, 8.5
func TestRemoveParentKeepsChild(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "hierarchy")

	if got := queryStrings(t, pool, `
SELECT c.code FROM programming_concepts c
JOIN programming_concepts p ON p.id = c.parent_id
WHERE p.code = 'prog.fundamentals.modules'`); !reflect.DeepEqual(got, []string{"prog.fundamentals.packages"}) {
		t.Fatalf("children of modules = %q, want packages", got)
	}
	childID := queryStrings(t, pool, `SELECT id::text FROM programming_concepts WHERE code = 'prog.fundamentals.packages'`)

	// The parent leaves the catalogue; the child stays as a root.
	res, err := Run(context.Background(), pool, fixtureOptions("orphan"))
	if err != nil {
		t.Fatalf("Run without the parent: %v", err)
	}
	if got := res.Tables[tableConcepts].Deleted; got != 1 {
		t.Errorf("concepts deleted = %d, want 1", got)
	}
	got := queryStrings(t, pool, `SELECT code || ' parent=' || COALESCE(parent_id::text, 'null') FROM programming_concepts`)
	if want := []string{"prog.fundamentals.packages parent=null"}; !reflect.DeepEqual(got, want) {
		t.Errorf("concepts = %q, want %q", got, want)
	}
	if after := queryStrings(t, pool, `SELECT id::text FROM programming_concepts`); !reflect.DeepEqual(after, childID) {
		t.Errorf("child ID changed: %q -> %q", childID, after)
	}
}

// Validates: Requirements 8.4, 8.5
func TestRemoveParentAndChildren(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "hierarchy")

	// Neither the parent nor its child is in the next catalogue.
	res := seedFixture(t, pool, "catalogue")
	if got := res.Tables[tableConcepts].Deleted; got != 2 {
		t.Errorf("concepts deleted = %d, want 2", got)
	}
	got := queryStrings(t, pool, `SELECT code FROM programming_concepts`)
	if want := []string{"prog.fundamentals.abstraction"}; !reflect.DeepEqual(got, want) {
		t.Errorf("concepts = %q, want %q", got, want)
	}
	if n := countRows(t, pool, tableObjectives); n != 1 {
		t.Errorf("objective rows = %d, want 1 (removed concepts' rows cascade)", n)
	}
	if got := queryStrings(t, pool, `SELECT name FROM tags`); !reflect.DeepEqual(got, []string{"abstraction"}) {
		t.Errorf("tags = %q, want only abstraction", got)
	}
}

// Validates: Requirements 9.4
func TestCancelledContextLeavesSeededDBUnchanged(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "hierarchy")
	before := snapshotDB(t, pool)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// A different catalogue, so any partial write would show.
	_, err := Run(ctx, pool, fixtureOptions("rich"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	requireSnapshotEqual(t, pool, before)
}

// Validates: Requirements 9.5
func TestEmptyRootKeepsSeededDB(t *testing.T) {
	pool := newTestPool(t)
	seedFixture(t, pool, "rich")
	before := snapshotDB(t, pool)

	for name, root := range map[string]string{
		"empty directory":   t.TempDir(),
		"missing directory": t.TempDir() + "/does-not-exist",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Run(context.Background(), pool, Options{Root: root, LangDir: fixtureOptions("rich").LangDir})
			if !errors.Is(err, ErrEmptyCatalogue) {
				t.Fatalf("Run error = %v, want ErrEmptyCatalogue", err)
			}
			requireSnapshotEqual(t, pool, before)
		})
	}
}
