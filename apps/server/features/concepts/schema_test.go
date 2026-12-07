package concepts_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	sqlstateUnique     = "23505"
	sqlstateForeignKey = "23503"
	sqlstateRestrict   = "23001"
	sqlstateCheck      = "23514"
)

func readMigration(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// requireViolation asserts err is a PgError with the given SQLSTATE and
// constraint name.
func requireViolation(t *testing.T, err error, code, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected PgError %s (%s), got %v", code, constraint, err)
	}
	if pgErr.Code != code || pgErr.ConstraintName != constraint {
		t.Fatalf("expected %s on %s, got %s on %q (%s)", code, constraint, pgErr.Code, pgErr.ConstraintName, pgErr.Message)
	}
}

func count(ctx context.Context, t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

func names(ctx context.Context, t *testing.T, pool *pgxpool.Pool, query string) []string {
	t.Helper()
	rows, err := pool.Query(ctx, query)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

// schemaObjects lists the tables, enum types and functions in schema public.
func schemaObjects(ctx context.Context, t *testing.T, pool *pgxpool.Pool) (tables, enums, funcs []string) {
	t.Helper()
	tables = names(ctx, t, pool, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'`)
	enums = names(ctx, t, pool, `SELECT t.typname FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname = 'public' AND t.typtype = 'e'`)
	funcs = names(ctx, t, pool, `SELECT p.proname FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'public'`)
	return tables, enums, funcs
}

func TestMigrationsUpDownUp(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	upNames := []string{
		"000004_create_programming_concepts.up.sql",
		"000005_create_concept_relations.up.sql",
		"000006_create_tags.up.sql",
		"000007_create_skill_similarity_mappings.up.sql",
	}
	downNames := []string{
		"000007_create_skill_similarity_mappings.down.sql",
		"000006_create_tags.down.sql",
		"000005_create_concept_relations.down.sql",
		"000004_create_programming_concepts.down.sql",
	}

	fullTables, fullEnums, fullFuncs := schemaObjects(ctx, t, pool)
	wantFullTables := []string{
		"concept_learning_objectives", "concept_prerequisites", "concept_related_concepts",
		"concept_tags", "programming_concepts", "skill_similarity_mappings", "skills", "tags",
	}
	if !reflect.DeepEqual(fullTables, wantFullTables) {
		t.Fatalf("tables after up = %v, want %v", fullTables, wantFullTables)
	}

	// Each down migration is applied one at a time, as `make migrate-down` does.
	for _, name := range downNames {
		if _, err := pool.Exec(ctx, readMigration(t, name)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
	}

	tables, enums, funcs := schemaObjects(ctx, t, pool)
	if want := []string{"skills"}; !reflect.DeepEqual(tables, want) {
		t.Errorf("tables at version 3 = %v, want %v", tables, want)
	}
	if want := []string{"skill_type"}; !reflect.DeepEqual(enums, want) {
		t.Errorf("enums at version 3 = %v, want %v", enums, want)
	}
	if want := []string{"set_updated_at"}; !reflect.DeepEqual(funcs, want) {
		t.Errorf("functions at version 3 = %v, want %v", funcs, want)
	}

	for _, name := range upNames {
		if _, err := pool.Exec(ctx, readMigration(t, name)); err != nil {
			t.Fatalf("re-apply %s: %v", name, err)
		}
	}
	tables, enums, funcs = schemaObjects(ctx, t, pool)
	if !reflect.DeepEqual(tables, fullTables) || !reflect.DeepEqual(enums, fullEnums) || !reflect.DeepEqual(funcs, fullFuncs) {
		t.Errorf("schema after second up differs: tables=%v enums=%v funcs=%v", tables, enums, funcs)
	}
}

func newConcept(code, slug string, level db.ConceptLevel, parent pgtype.Int8) db.CreateConceptParams {
	return db.CreateConceptParams{
		Code:        code,
		Name:        "Name " + slug,
		Slug:        slug,
		Description: "Description of " + slug,
		Level:       level,
		Category:    "core",
		ParentID:    parent,
	}
}

func mustConcept(ctx context.Context, t *testing.T, q *db.Queries, code, slug string, parent pgtype.Int8) db.ProgrammingConcept {
	t.Helper()
	c, err := q.CreateConcept(ctx, newConcept(code, slug, db.ConceptLevelBasic, parent))
	if err != nil {
		t.Fatalf("create %s: %v", code, err)
	}
	return c
}

func TestConceptConstraints(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)

	base := mustConcept(ctx, t, q, "prog.base", "base", pgtype.Int8{})

	tests := []struct {
		name       string
		mutate     func(p *db.CreateConceptParams)
		state      string
		constraint string
	}{
		{"malformed code", func(p *db.CreateConceptParams) { p.Code = "Prog.bad"; p.Slug = "bad" }, sqlstateCheck, "programming_concepts_code_format"},
		{"code without prog prefix", func(p *db.CreateConceptParams) { p.Code = "other.x"; p.Slug = "x" }, sqlstateCheck, "programming_concepts_code_format"},
		{"code and slug mismatch", func(p *db.CreateConceptParams) { p.Code = "prog.one"; p.Slug = "two" }, sqlstateCheck, "programming_concepts_code_ends_with_slug"},
		{"non kebab slug", func(p *db.CreateConceptParams) { p.Code = "prog.a.b"; p.Slug = "a.b" }, sqlstateCheck, "programming_concepts_slug_format"},
		{"non kebab category", func(p *db.CreateConceptParams) { p.Category = "Not Kebab" }, sqlstateCheck, "programming_concepts_category_format"},
		{"blank name", func(p *db.CreateConceptParams) { p.Name = "   " }, sqlstateCheck, "programming_concepts_name_not_blank"},
		{"blank description", func(p *db.CreateConceptParams) { p.Description = "" }, sqlstateCheck, "programming_concepts_description_not_blank"},
		{"duplicate code", func(p *db.CreateConceptParams) {
			p.Code = base.Code
			p.Slug = base.Slug
			p.Level = db.ConceptLevelAdvanced
		}, sqlstateUnique, "programming_concepts_code_key"},
		{"duplicate level and slug", func(p *db.CreateConceptParams) {
			p.Code = "prog.other.base"
			p.Slug = base.Slug
		}, sqlstateUnique, "programming_concepts_level_slug_key"},
		{"unknown parent", func(p *db.CreateConceptParams) { p.ParentID = pgtype.Int8{Int64: base.ID + 9999, Valid: true} }, sqlstateForeignKey, "programming_concepts_parent_id_fkey"},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := newConcept("prog.case"+string(rune('a'+i)), "case"+string(rune('a'+i)), db.ConceptLevelBasic, pgtype.Int8{})
			tc.mutate(&p)
			_, err := q.CreateConcept(ctx, p)
			requireViolation(t, err, tc.state, tc.constraint)
		})
	}

	t.Run("self parent", func(t *testing.T) {
		_, err := pool.Exec(ctx, `UPDATE programming_concepts SET parent_id = id WHERE id = $1`, base.ID)
		requireViolation(t, err, sqlstateCheck, "programming_concepts_no_self_parent")
	})

	t.Run("valid nested code is accepted", func(t *testing.T) {
		mustConcept(ctx, t, q, "prog.base.child-one", "child-one", pgtype.Int8{Int64: base.ID, Valid: true})
	})
}

func TestConceptDeleteBehaviour(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)

	parent := mustConcept(ctx, t, q, "prog.parent", "parent", pgtype.Int8{})
	leaf := mustConcept(ctx, t, q, "prog.parent.leaf", "leaf", pgtype.Int8{Int64: parent.ID, Valid: true})
	other := mustConcept(ctx, t, q, "prog.other", "other", pgtype.Int8{})

	// Attach every kind of dependent row to the leaf, in both directions
	// where the table is keyed by two concepts.
	if err := q.AddConceptPrerequisite(ctx, db.AddConceptPrerequisiteParams{ConceptID: leaf.ID, PrerequisiteConceptID: other.ID}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddConceptPrerequisite(ctx, db.AddConceptPrerequisiteParams{ConceptID: other.ID, PrerequisiteConceptID: leaf.ID}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddRelatedConcept(ctx, db.AddRelatedConceptParams{ConceptID: leaf.ID, RelatedConceptID: other.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.AddConceptLearningObjective(ctx, db.AddConceptLearningObjectiveParams{ConceptID: leaf.ID, Objective: "Explain it"}); err != nil {
		t.Fatal(err)
	}
	tag, err := q.UpsertTag(ctx, "shared-tag")
	if err != nil {
		t.Fatal(err)
	}
	if err := q.AddTagToConcept(ctx, db.AddTagToConceptParams{ConceptID: leaf.ID, TagID: tag.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CreateSimilarityMapping(ctx, mapping(leaf.ID, "bash.functions", "go.functions")); err != nil {
		t.Fatal(err)
	}

	t.Run("parent with children is restricted", func(t *testing.T) {
		_, err := q.DeleteConcept(ctx, parent.ID)
		// RESTRICT (unlike NO ACTION) reports restrict_violation, not 23503.
		requireViolation(t, err, sqlstateRestrict, "programming_concepts_parent_id_fkey")
		if n := count(ctx, t, pool, `SELECT count(*) FROM programming_concepts WHERE id = $1`, parent.ID); n != 1 {
			t.Fatalf("parent rows = %d, want 1", n)
		}
	})

	t.Run("tag in use cannot be deleted", func(t *testing.T) {
		_, err := pool.Exec(ctx, `DELETE FROM tags WHERE id = $1`, tag.ID)
		requireViolation(t, err, sqlstateRestrict, "concept_tags_tag_id_fkey")
	})

	t.Run("leaf delete cascades", func(t *testing.T) {
		rows, err := q.DeleteConcept(ctx, leaf.ID)
		if err != nil || rows != 1 {
			t.Fatalf("delete leaf: rows=%d err=%v", rows, err)
		}
		checks := []struct{ name, query string }{
			{"prerequisites", `SELECT count(*) FROM concept_prerequisites WHERE concept_id = $1 OR prerequisite_concept_id = $1`},
			{"related", `SELECT count(*) FROM concept_related_concepts WHERE concept_id = $1 OR related_concept_id = $1`},
			{"objectives", `SELECT count(*) FROM concept_learning_objectives WHERE concept_id = $1`},
			{"tag links", `SELECT count(*) FROM concept_tags WHERE concept_id = $1`},
			{"mappings", `SELECT count(*) FROM skill_similarity_mappings WHERE skill_id = $1`},
		}
		for _, c := range checks {
			if n := count(ctx, t, pool, c.query, leaf.ID); n != 0 {
				t.Errorf("%s left behind: %d", c.name, n)
			}
		}
		if n := count(ctx, t, pool, `SELECT count(*) FROM tags WHERE id = $1`, tag.ID); n != 1 {
			t.Errorf("tag rows = %d, want 1 (tags survive concept deletion)", n)
		}
		if n := count(ctx, t, pool, `SELECT count(*) FROM programming_concepts WHERE id = $1`, other.ID); n != 1 {
			t.Errorf("unrelated concept rows = %d, want 1", n)
		}
	})

	t.Run("parent deletable once children are gone", func(t *testing.T) {
		if rows, err := q.DeleteConcept(ctx, parent.ID); err != nil || rows != 1 {
			t.Fatalf("delete parent: rows=%d err=%v", rows, err)
		}
	})
}

func mapping(skillID int64, source, target string) db.CreateSimilarityMappingParams {
	return db.CreateSimilarityMappingParams{
		SkillID: skillID, Source: source, Target: target,
		ScoresPurpose: 0.5, ScoresSyntax: 0.5, ScoresSemantics: 0.5, ScoresBehaviour: 0.5,
		ScoresMemory: 0.5, ScoresTypeSystem: 0.5, ScoresRuntime: 0.5, OverallSimilarity: 0.5,
		Relationship:   db.SimilarityRelationshipSimilar,
		LearningAction: db.LearningActionAdapt,
	}
}

func TestDuplicateRelationships(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)

	a := mustConcept(ctx, t, q, "prog.a", "a", pgtype.Int8{})
	b := mustConcept(ctx, t, q, "prog.b", "b", pgtype.Int8{})
	tag, err := q.UpsertTag(ctx, "some-tag")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("prerequisite", func(t *testing.T) {
		arg := db.AddConceptPrerequisiteParams{ConceptID: a.ID, PrerequisiteConceptID: b.ID}
		for range 2 {
			if err := q.AddConceptPrerequisite(ctx, arg); err != nil {
				t.Fatalf("add: %v", err)
			}
		}
		if n := count(ctx, t, pool, `SELECT count(*) FROM concept_prerequisites`); n != 1 {
			t.Fatalf("rows = %d, want 1", n)
		}
		_, err := pool.Exec(ctx, `INSERT INTO concept_prerequisites VALUES ($1, $2)`, a.ID, b.ID)
		requireViolation(t, err, sqlstateUnique, "concept_prerequisites_pkey")
	})

	t.Run("related", func(t *testing.T) {
		arg := db.AddRelatedConceptParams{ConceptID: a.ID, RelatedConceptID: b.ID}
		for range 2 {
			if err := q.AddRelatedConcept(ctx, arg); err != nil {
				t.Fatalf("add: %v", err)
			}
		}
		if n := count(ctx, t, pool, `SELECT count(*) FROM concept_related_concepts`); n != 2 {
			t.Fatalf("rows = %d, want 2 (one per direction)", n)
		}
		_, err := pool.Exec(ctx, `INSERT INTO concept_related_concepts VALUES ($1, $2)`, a.ID, b.ID)
		requireViolation(t, err, sqlstateUnique, "concept_related_concepts_pkey")
	})

	t.Run("tag link", func(t *testing.T) {
		arg := db.AddTagToConceptParams{ConceptID: a.ID, TagID: tag.ID}
		for range 2 {
			if err := q.AddTagToConcept(ctx, arg); err != nil {
				t.Fatalf("add: %v", err)
			}
		}
		if n := count(ctx, t, pool, `SELECT count(*) FROM concept_tags`); n != 1 {
			t.Fatalf("rows = %d, want 1", n)
		}
		_, err := pool.Exec(ctx, `INSERT INTO concept_tags VALUES ($1, $2)`, a.ID, tag.ID)
		requireViolation(t, err, sqlstateUnique, "concept_tags_pkey")
	})

	t.Run("tag name", func(t *testing.T) {
		again, err := q.UpsertTag(ctx, "some-tag")
		if err != nil || again.ID != tag.ID {
			t.Fatalf("upsert existing tag: id=%d want %d err=%v", again.ID, tag.ID, err)
		}
		_, err = pool.Exec(ctx, `INSERT INTO tags (name) VALUES ('some-tag')`)
		requireViolation(t, err, sqlstateUnique, "tags_name_key")
	})

	t.Run("mapping", func(t *testing.T) {
		if _, err := q.CreateSimilarityMapping(ctx, mapping(a.ID, "bash.functions", "go.functions")); err != nil {
			t.Fatal(err)
		}
		_, err := q.CreateSimilarityMapping(ctx, mapping(a.ID, "bash.functions", "go.functions"))
		requireViolation(t, err, sqlstateUnique, "skill_similarity_mappings_skill_source_target_key")
		// The reverse direction is a separate row.
		if _, err := q.CreateSimilarityMapping(ctx, mapping(a.ID, "go.functions", "bash.functions")); err != nil {
			t.Fatalf("reverse mapping: %v", err)
		}
		if n := count(ctx, t, pool, `SELECT count(*) FROM skill_similarity_mappings`); n != 2 {
			t.Fatalf("rows = %d, want 2", n)
		}
	})
}
