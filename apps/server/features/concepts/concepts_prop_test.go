package concepts_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"pgregory.net/rapid"
)

// scoreFields lists the eight score columns of skill_similarity_mappings and
// how to set each one on the insert parameters.
var scoreFields = []struct {
	name string
	set  func(p *db.CreateSimilarityMappingParams, v float64)
	get  func(m db.SkillSimilarityMapping) float64
}{
	{"purpose", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresPurpose = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresPurpose }},
	{"syntax", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresSyntax = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresSyntax }},
	{"semantics", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresSemantics = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresSemantics }},
	{"behaviour", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresBehaviour = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresBehaviour }},
	{"memory", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresMemory = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresMemory }},
	{"type_system", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresTypeSystem = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresTypeSystem }},
	{"runtime", func(p *db.CreateSimilarityMappingParams, v float64) { p.ScoresRuntime = v }, func(m db.SkillSimilarityMapping) float64 { return m.ScoresRuntime }},
	{"overall", func(p *db.CreateSimilarityMappingParams, v float64) { p.OverallSimilarity = v }, func(m db.SkillSimilarityMapping) float64 { return m.OverallSimilarity }},
}

// TestScoreRangeProp checks that every score column and overall_similarity
// accepts values in [0,1] with up to three decimals and reads them back
// equal, and rejects values outside [0,1] with a check violation.
//
// Values are generated as whole thousandths. A value such as 1.0004 would be
// rounded to 1.000 by NUMERIC(4,3) before the check runs, so the rejected
// range starts one thousandth outside [0,1] and ends at the column's limit of
// 9.999 (larger values fail with a numeric overflow instead).
//
// **Validates: Requirements A7**
func TestScoreRangeProp(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	skill := mustConcept(ctx, t, q, "prog.score", "score", pgtype.Int8{})
	src := mustConstruct(ctx, t, pool, "python.function", "python")
	dst := mustConstruct(ctx, t, pool, "go.function", "go")

	rapid.Check(t, func(rt *rapid.T) {
		if _, err := pool.Exec(ctx, `DELETE FROM skill_similarity_mappings`); err != nil {
			rt.Fatalf("clear mappings: %v", err)
		}
		field := scoreFields[rapid.IntRange(0, len(scoreFields)-1).Draw(rt, "field")]
		valid := rapid.Bool().Draw(rt, "valid")
		var thousandths int
		if valid {
			thousandths = rapid.IntRange(0, 1000).Draw(rt, "thousandths")
		} else {
			thousandths = rapid.OneOf(
				rapid.IntRange(-9999, -1),
				rapid.IntRange(1001, 9999),
			).Draw(rt, "thousandths")
		}
		value := float64(thousandths) / 1000

		p := mappingParams(skill.ID, "python", "go", constructID(src), constructID(dst))
		field.set(&p, value)
		row, err := q.CreateSimilarityMapping(ctx, p)

		if !valid {
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
				rt.Fatalf("%s=%v: want check violation 23514, got %v", field.name, value, err)
			}
			return
		}
		if err != nil {
			rt.Fatalf("%s=%v: want accepted, got %v", field.name, value, err)
		}
		if got := field.get(row); got != value {
			rt.Fatalf("%s: returned %v, want %v", field.name, got, value)
		}
		read, err := q.GetSimilarityMapping(ctx, row.ID)
		if err != nil {
			rt.Fatalf("read back: %v", err)
		}
		if got := field.get(read); got != value {
			rt.Fatalf("%s: read back %v, want %v", field.name, got, value)
		}
	})
}

// TestObjectiveOrderProp checks that learning objectives come back in the
// order they were inserted, and that any reordering done in one transaction
// (positions rewritten under the deferred unique constraint) is what a later
// read returns.
//
// **Validates: Requirements A6**
func TestObjectiveOrderProp(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	concept := mustConcept(ctx, t, q, "prog.order", "order", pgtype.Int8{})

	rapid.Check(t, func(rt *rapid.T) {
		if _, err := pool.Exec(ctx, `DELETE FROM concept_learning_objectives`); err != nil {
			rt.Fatalf("clear objectives: %v", err)
		}
		want := rapid.SliceOfN(rapid.StringMatching(`[a-z]{1,12}`), 0, 8).Draw(rt, "objectives")
		if err := q.AddConceptLearningObjectives(ctx, db.AddConceptLearningObjectivesParams{ConceptID: concept.ID, Objectives: want}); err != nil {
			rt.Fatalf("insert: %v", err)
		}
		rows, err := q.ListConceptLearningObjectives(ctx, concept.ID)
		if err != nil {
			rt.Fatalf("list: %v", err)
		}
		if got := objectiveTexts(rows); !slices.Equal(got, want) {
			rt.Fatalf("insert order: got %v, want %v", got, want)
		}

		reordered := rapid.Permutation(rows).Draw(rt, "permutation")
		tx, err := pool.Begin(ctx)
		if err != nil {
			rt.Fatalf("begin: %v", err)
		}
		defer tx.Rollback(ctx) //nolint:errcheck
		qt := q.WithTx(tx)
		for i, r := range reordered {
			if _, err := qt.UpdateConceptLearningObjective(ctx, db.UpdateConceptLearningObjectiveParams{ID: r.ID, Objective: r.Objective, Position: int32(i)}); err != nil {
				rt.Fatalf("update position %d: %v", i, err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			rt.Fatalf("commit reorder: %v", err)
		}

		after, err := q.ListConceptLearningObjectives(ctx, concept.ID)
		if err != nil {
			rt.Fatalf("list after reorder: %v", err)
		}
		if got, wantOrder := objectiveTexts(after), objectiveTexts(reordered); !slices.Equal(got, wantOrder) {
			rt.Fatalf("after reorder: got %v, want %v", got, wantOrder)
		}
		for i, r := range after {
			if int(r.Position) != i {
				rt.Fatalf("objective %q has position %d, want %d", r.Objective, r.Position, i)
			}
		}
	})
}

func objectiveTexts(rows []db.ConceptLearningObjective) []string {
	out := []string{}
	for _, r := range rows {
		out = append(out, r.Objective)
	}
	return out
}
