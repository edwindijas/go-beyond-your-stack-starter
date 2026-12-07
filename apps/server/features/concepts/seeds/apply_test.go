package seeds

import (
	"context"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

func strp(s string) *string { return &s }

func smokePlan() *plan {
	return &plan{
		constructs: []constructRow{
			{code: "go.func", language: "go", name: "func", description: "d"},
			{code: "python.def", language: "python", name: "def", description: "d"},
		},
		concepts: []conceptRow{
			{code: "prog.basic.a", name: "A", slug: "a", description: "d", level: "basic", category: "c"},
			{code: "prog.basic.b", name: "B", slug: "b", description: "d", level: "basic", category: "c", parentCode: strp("prog.basic.a")},
		},
		tags:       []string{"t1", "t2"},
		objectives: []objectiveRow{{"prog.basic.a", 0, "o0"}, {"prog.basic.a", 1, "o1"}, {"prog.basic.b", 0, "o0"}},
		prereqs:    []pairRow{{"prog.basic.b", "prog.basic.a"}},
		related:    []pairRow{{"prog.basic.a", "prog.basic.b"}, {"prog.basic.b", "prog.basic.a"}},
		conceptTag: []pairRow{{"prog.basic.a", "t1"}, {"prog.basic.b", "t2"}},
		mappings: []mappingRow{
			{conceptCode: "prog.basic.a", srcLang: "go", tgtLang: "python", srcCode: strp("go.func"), tgtCode: strp("python.def"),
				scores: catalogue.Scores{Purpose: 0.5, Syntax: 0.25}, overall: 0.4, relationship: "similar", action: "adapt"},
			{conceptCode: "prog.basic.a", srcLang: "python", tgtLang: "go", srcCode: strp("python.def"),
				relationship: catalogue.RelNone, action: catalogue.ActionNew},
		},
	}
}

func runApply(t *testing.T, pool *pgxpool.Pool, p *plan) Result {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	res, err := apply(ctx, db.New(tx), p)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return res
}

func total(r Result) (ins, upd, del int) {
	for _, tr := range r.Tables {
		ins += tr.Inserted
		upd += tr.Updated
		del += tr.Deleted
	}
	return
}

func TestApplySmoke(t *testing.T) {
	pool := testdb.New(t)
	p := smokePlan()

	res := runApply(t, pool, p)
	want := map[string]int{
		tableConstructs: 2, tableConcepts: 2, tableTags: 2, tableObjectives: 3,
		tablePrereqs: 1, tableRelated: 2, tableConceptTags: 2, tableMappings: 2,
	}
	for table, n := range want {
		if got := res.Tables[table].Inserted; got != n {
			t.Errorf("%s inserted = %d, want %d", table, got, n)
		}
	}
	if got := res.Tables[tableConcepts].Updated; got != 0 {
		t.Errorf("concepts updated = %d, want 0 (parent set is part of the insert)", got)
	}

	// Second run changes nothing.
	if ins, upd, del := total(runApply(t, pool, p)); ins+upd+del != 0 {
		t.Errorf("second run: inserted=%d updated=%d deleted=%d, want all 0", ins, upd, del)
	}

	// Edit: rename, shrink objectives, drop a tag, drop the parent concept's
	// child, drop a construct and its mappings.
	p2 := smokePlan()
	p2.concepts = p2.concepts[:1]
	p2.concepts[0].name = "A2"
	p2.objectives = p2.objectives[:1]
	p2.prereqs, p2.related = nil, nil
	p2.conceptTag = p2.conceptTag[:1]
	p2.tags = []string{"t1"}
	p2.constructs = p2.constructs[:1]
	p2.mappings = nil

	res = runApply(t, pool, p2)
	wantDel := map[string]int{
		tableConstructs: 1, tableConcepts: 1, tableTags: 1, tableObjectives: 1,
		tableMappings: 2,
	}
	for table, n := range wantDel {
		if got := res.Tables[table].Deleted; got != n {
			t.Errorf("%s deleted = %d, want %d", table, got, n)
		}
	}
	if got := res.Tables[tableConcepts].Updated; got != 1 {
		t.Errorf("concepts updated = %d, want 1", got)
	}

	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM concept_related_concepts`).Scan(&n); err != nil || n != 0 {
		t.Errorf("related rows = %d, err %v, want 0", n, err)
	}
}
