package seeds

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// dataDirOptions returns Options that load every catalogue under
// testdata/<name> (programming/ and lang/).
func dataDirOptions(name string) Options {
	return Options{DataDir: filepath.Join("testdata", name)}
}

// Validates: Requirements 7.5, 7.6, 9.1
func TestSeedProgrammingAndSkillCatalogue(t *testing.T) {
	pool := newTestPool(t)

	res, err := Run(context.Background(), pool, dataDirOptions("withskills"))
	if err != nil {
		t.Fatalf("seed with a skill catalogue: %v", err)
	}
	if got := res.Tables[tableConcepts].Inserted; got != 3 {
		t.Errorf("concepts inserted = %d, want 3", got)
	}

	got := queryStrings(t, pool, `
SELECT code || ' ' || catalogue || ' ' || array_to_string(supported, ',') || ' ' || learning_order
FROM programming_concepts ORDER BY code`)
	want := []string{
		"prog.fundamentals.abstraction programming * 10",
		"react.components react react 10",
		"react.jsx react react 20",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("concept rows = %q, want %q", got, want)
	}

	// A skill concept resolves its prog. prerequisite to the programming row.
	prereqs := queryStrings(t, pool, `
SELECT c.code || ' -> ' || p.code
FROM concept_prerequisites cp
JOIN programming_concepts c ON c.id = cp.concept_id
JOIN programming_concepts p ON p.id = cp.prerequisite_concept_id`)
	if want := []string{"react.components -> prog.fundamentals.abstraction"}; !reflect.DeepEqual(prereqs, want) {
		t.Errorf("prerequisites = %q, want %q", prereqs, want)
	}
}

// Validates: Requirements 7.5, 9.1
func TestSeedSkillCatalogueSecondRunChangesNothing(t *testing.T) {
	pool := newTestPool(t)
	opts := dataDirOptions("withskills")
	if _, err := Run(context.Background(), pool, opts); err != nil {
		t.Fatalf("first seed: %v", err)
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

// Validates: Requirements 7.6
func TestSeedInvalidSkillCatalogueWritesNothing(t *testing.T) {
	pool := newTestPool(t)
	if _, err := Run(context.Background(), pool, dataDirOptions("noskills")); err != nil {
		t.Fatalf("seed programming only: %v", err)
	}
	before := snapshotDB(t, pool)

	_, err := Run(context.Background(), pool, dataDirOptions("badskills"))
	if err == nil {
		t.Fatal("Run with an invalid skill catalogue returned nil, want an error")
	}
	if !strings.Contains(err.Error(), "components") || !strings.Contains(err.Error(), "nope") {
		t.Errorf("error does not list the issue for the bad concept:\n%v", err)
	}
	requireSnapshotEqual(t, pool, before)
}

// Validates: Requirements 7.7
func TestSeedWithoutSkillCatalogueSucceeds(t *testing.T) {
	pool := newTestPool(t)

	res, err := Run(context.Background(), pool, dataDirOptions("noskills"))
	if err != nil {
		t.Fatalf("seed programming only: %v", err)
	}
	if got := res.Tables[tableConcepts].Inserted; got != 1 {
		t.Errorf("concepts inserted = %d, want 1", got)
	}
	got := queryStrings(t, pool, `SELECT DISTINCT catalogue FROM programming_concepts`)
	if want := []string{"programming"}; !reflect.DeepEqual(got, want) {
		t.Errorf("catalogues = %q, want %q", got, want)
	}
}

// Validates: Requirements 7.5
func TestSeedRemovingSkillCatalogueDeletesItsConcepts(t *testing.T) {
	pool := newTestPool(t)
	if _, err := Run(context.Background(), pool, dataDirOptions("withskills")); err != nil {
		t.Fatalf("seed with skills: %v", err)
	}
	res, err := Run(context.Background(), pool, dataDirOptions("noskills"))
	if err != nil {
		t.Fatalf("seed without skills: %v", err)
	}
	if got := res.Tables[tableConcepts].Deleted; got != 2 {
		t.Errorf("concepts deleted = %d, want 2", got)
	}
}
