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
	tables = names(ctx, t, pool, `SELECT tablename FROM pg_tables
		WHERE schemaname = 'public' AND tablename <> 'schema_migrations'`)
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
		"000008_constructs_and_mapping_fks.up.sql",
	}
	downNames := []string{
		"000008_constructs_and_mapping_fks.down.sql",
		"000007_create_skill_similarity_mappings.down.sql",
		"000006_create_tags.down.sql",
		"000005_create_concept_relations.down.sql",
		"000004_create_programming_concepts.down.sql",
	}

	// This test covers migrations 4-8 only; roll back the auth and
	// user_skills migrations (9-11) that testdb also applied.
	for _, name := range []string{
		"000020_create_task_submissions.down.sql",
		"000019_create_concept_snippets.down.sql",
		"000017_create_concept_tasks.down.sql",
		"000014_create_user_path_tasks.down.sql",
		"000013_create_user_path.down.sql",
		"000011_create_user_skills.down.sql",
		"000010_create_auth_tokens.down.sql",
		"000009_create_users.down.sql",
	} {
		if _, err := pool.Exec(ctx, readMigration(t, name)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
	}
	fullTables, fullEnums, fullFuncs := schemaObjects(ctx, t, pool)
	wantFullTables := []string{
		"concept_learning_objectives", "concept_prerequisites", "concept_related_concepts",
		"concept_tags", "constructs", "programming_concepts", "skill_similarity_mappings", "skills", "tags",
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

// columnNames returns the column names of a table, sorted.
func columnNames(ctx context.Context, t *testing.T, pool *pgxpool.Pool, table string) []string {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1`, table)
	if err != nil {
		t.Fatal(err)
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

// TestMappingsDownRestoresOldSchema applies 000008 down with data present and
// checks the old text columns come back (Requirement 1.5), then up again.
func TestMappingsDownRestoresOldSchema(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)

	skill := mustConcept(ctx, t, q, "prog.down", "down", pgtype.Int8{})
	src := mustConstruct(ctx, t, pool, "bash.functions", "bash")
	dst := mustConstruct(ctx, t, pool, "go.functions", "go")
	insertMapping(ctx, t, pool, skill.ID, "bash", "go", &src.id, &dst.id, "similar")
	// An empty mapping has no target construct and cannot survive the down.
	insertMapping(ctx, t, pool, skill.ID, "bash", "python", &src.id, nil, "none")

	if _, err := pool.Exec(ctx, readMigration(t, "000008_constructs_and_mapping_fks.down.sql")); err != nil {
		t.Fatalf("down: %v", err)
	}
	wantOld := []string{
		"created_at", "id", "learning_action", "overall_similarity", "relationship", "scores_behaviour",
		"scores_memory", "scores_purpose", "scores_runtime", "scores_semantics", "scores_syntax",
		"scores_type_system", "skill_id", "source", "target", "updated_at",
	}
	if got := columnNames(ctx, t, pool, "skill_similarity_mappings"); !reflect.DeepEqual(got, wantOld) {
		t.Fatalf("columns after down = %v, want %v", got, wantOld)
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'constructs'`); n != 0 {
		t.Fatalf("constructs table still exists after down")
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM skill_similarity_mappings`); n != 1 {
		t.Fatalf("rows after down = %d, want 1 (empty mapping deleted)", n)
	}
	var source, target string
	if err := pool.QueryRow(ctx, `SELECT source, target FROM skill_similarity_mappings`).Scan(&source, &target); err != nil {
		t.Fatal(err)
	}
	if source != "bash.functions" || target != "go.functions" {
		t.Fatalf("restored source/target = %q/%q", source, target)
	}
	// The old unique key and format checks are back.
	_, err := pool.Exec(ctx, `INSERT INTO skill_similarity_mappings
		(skill_id, source, target, scores_purpose, scores_syntax, scores_semantics, scores_behaviour,
		 scores_memory, scores_type_system, scores_runtime, overall_similarity, relationship, learning_action)
		VALUES ($1, 'bash.functions', 'go.functions', 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 'similar', 'adapt')`, skill.ID)
	requireViolation(t, err, sqlstateUnique, "skill_similarity_mappings_skill_source_target_key")

	if _, err := pool.Exec(ctx, readMigration(t, "000008_constructs_and_mapping_fks.up.sql")); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM skill_similarity_mappings`); n != 0 {
		t.Fatalf("rows after up = %d, want 0 (up clears mappings)", n)
	}
}

func TestConstructsSchema(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	t.Run("columns", func(t *testing.T) {
		want := []string{"code", "created_at", "description", "id", "language", "name", "updated_at"}
		if got := columnNames(ctx, t, pool, "constructs"); !reflect.DeepEqual(got, want) {
			t.Fatalf("columns = %v, want %v", got, want)
		}
		var identity, dataType string
		if err := pool.QueryRow(ctx, `SELECT identity_generation, data_type FROM information_schema.columns
			WHERE table_name = 'constructs' AND column_name = 'id'`).Scan(&identity, &dataType); err != nil {
			t.Fatal(err)
		}
		if identity != "ALWAYS" || dataType != "bigint" {
			t.Fatalf("id = %s %s, want generated-always bigint", identity, dataType)
		}
		for _, col := range []string{"code", "language", "name", "description"} {
			var nullable string
			if err := pool.QueryRow(ctx, `SELECT is_nullable FROM information_schema.columns
				WHERE table_name = 'constructs' AND column_name = $1`, col).Scan(&nullable); err != nil {
				t.Fatal(err)
			}
			if nullable != "NO" {
				t.Errorf("%s is nullable", col)
			}
		}
	})

	t.Run("id is generated", func(t *testing.T) {
		_, err := pool.Exec(ctx, `INSERT INTO constructs (id, code, language, name, description)
			VALUES (999, 'go.x', 'go', 'X', 'x')`)
		if err == nil {
			t.Fatal("explicit id accepted, want error")
		}
	})

	a := mustConstruct(ctx, t, pool, "go.functions", "go")

	tests := []struct {
		name       string
		code       string
		language   string
		cname      string
		state      string
		constraint string
	}{
		{"prefix differs from language", "go.other", "python", "N", sqlstateCheck, "constructs_code_prefix"},
		{"code without dot", "gofunc", "gofunc", "N", sqlstateCheck, "constructs_code_format"},
		{"uppercase code", "go.Funcs", "go", "N", sqlstateCheck, "constructs_code_format"},
		{"blank name", "go.blank", "go", "   ", sqlstateCheck, "constructs_name_not_blank"},
		{"duplicate code", a.code, "go", "N", sqlstateUnique, "constructs_code_key"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, `INSERT INTO constructs (code, language, name, description) VALUES ($1, $2, $3, 'd')`,
				tc.code, tc.language, tc.cname)
			requireViolation(t, err, tc.state, tc.constraint)
		})
	}

	t.Run("valid dotted code is accepted", func(t *testing.T) {
		mustConstruct(ctx, t, pool, "c++.std.vector", "c++")
	})

	t.Run("update refreshes updated_at", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE constructs SET updated_at = now() - interval '1 day' WHERE id = $1`, a.id); err != nil {
			t.Fatal(err)
		}
		// The trigger overrides the manual value on every update.
		if n := count(ctx, t, pool, `SELECT count(*) FROM constructs WHERE id = $1 AND updated_at > now() - interval '1 minute'`, a.id); n != 1 {
			t.Fatalf("updated_at not refreshed by trigger")
		}
	})
}

type construct struct {
	id   int64
	code string
}

func mustConstruct(ctx context.Context, t *testing.T, pool *pgxpool.Pool, code, language string) construct {
	t.Helper()
	c := construct{code: code}
	err := pool.QueryRow(ctx, `INSERT INTO constructs (code, language, name, description)
		VALUES ($1, $2, 'Name ' || $1, 'Description') RETURNING id`, code, language).Scan(&c.id)
	if err != nil {
		t.Fatalf("create construct %s: %v", code, err)
	}
	return c
}

const insertMappingSQL = `INSERT INTO skill_similarity_mappings
	(skill_id, source_language, target_language, source_construct_id, target_construct_id,
	 scores_purpose, scores_syntax, scores_semantics, scores_behaviour,
	 scores_memory, scores_type_system, scores_runtime, overall_similarity, relationship, learning_action)
	VALUES ($1, $2, $3, $4, $5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, $6::similarity_relationship, 'adapt')`

// tryMapping inserts a mapping with raw SQL so these tests do not depend on
// the generated sqlc code. A nil construct pointer inserts NULL.
func tryMapping(ctx context.Context, pool *pgxpool.Pool, skillID int64, srcLang, dstLang string, src, dst *int64, relationship string) error {
	_, err := pool.Exec(ctx, insertMappingSQL, skillID, srcLang, dstLang, src, dst, relationship)
	return err
}

func insertMapping(ctx context.Context, t *testing.T, pool *pgxpool.Pool, skillID int64, srcLang, dstLang string, src, dst *int64, relationship string) {
	t.Helper()
	if err := tryMapping(ctx, pool, skillID, srcLang, dstLang, src, dst, relationship); err != nil {
		t.Fatalf("insert mapping %s->%s: %v", srcLang, dstLang, err)
	}
}

func TestMappingConstraints(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)

	skill := mustConcept(ctx, t, q, "prog.map", "map", pgtype.Int8{})
	other := mustConcept(ctx, t, q, "prog.other-map", "other-map", pgtype.Int8{})
	src := mustConstruct(ctx, t, pool, "bash.functions", "bash")
	dst := mustConstruct(ctx, t, pool, "go.functions", "go")
	dst2 := mustConstruct(ctx, t, pool, "go.methods", "go")
	missing := dst2.id + 9999

	t.Run("columns", func(t *testing.T) {
		for _, col := range []string{"source_language", "target_language"} {
			var nullable string
			if err := pool.QueryRow(ctx, `SELECT is_nullable FROM information_schema.columns
				WHERE table_name = 'skill_similarity_mappings' AND column_name = $1`, col).Scan(&nullable); err != nil {
				t.Fatal(err)
			}
			if nullable != "NO" {
				t.Errorf("%s is nullable", col)
			}
		}
		for _, col := range []string{"source_construct_id", "target_construct_id"} {
			var nullable string
			if err := pool.QueryRow(ctx, `SELECT is_nullable FROM information_schema.columns
				WHERE table_name = 'skill_similarity_mappings' AND column_name = $1`, col).Scan(&nullable); err != nil {
				t.Fatal(err)
			}
			if nullable != "YES" {
				t.Errorf("%s is not nullable", col)
			}
		}
	})

	t.Run("unknown source construct", func(t *testing.T) {
		err := tryMapping(ctx, pool, skill.ID, "bash", "go", &missing, &dst.id, "similar")
		requireViolation(t, err, sqlstateForeignKey, "skill_similarity_mappings_source_construct_id_fkey")
	})
	t.Run("unknown target construct", func(t *testing.T) {
		err := tryMapping(ctx, pool, skill.ID, "bash", "go", &src.id, &missing, "similar")
		requireViolation(t, err, sqlstateForeignKey, "skill_similarity_mappings_target_construct_id_fkey")
	})
	t.Run("missing language", func(t *testing.T) {
		_, err := pool.Exec(ctx, `INSERT INTO skill_similarity_mappings
			(skill_id, source_construct_id, target_construct_id, scores_purpose, scores_syntax, scores_semantics,
			 scores_behaviour, scores_memory, scores_type_system, scores_runtime, overall_similarity, relationship, learning_action)
			VALUES ($1, $2, $3, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 'similar', 'adapt')`, skill.ID, src.id, dst.id)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23502" {
			t.Fatalf("expected not-null violation, got %v", err)
		}
	})
	t.Run("same source and target language", func(t *testing.T) {
		err := tryMapping(ctx, pool, skill.ID, "go", "go", &dst.id, &dst2.id, "similar")
		requireViolation(t, err, sqlstateCheck, "skill_similarity_mappings_languages_differ")
	})

	t.Run("none requires a null target", func(t *testing.T) {
		err := tryMapping(ctx, pool, skill.ID, "bash", "go", &src.id, &dst.id, "none")
		requireViolation(t, err, sqlstateCheck, "skill_similarity_mappings_empty_iff_none")
	})
	t.Run("null target requires none", func(t *testing.T) {
		err := tryMapping(ctx, pool, skill.ID, "bash", "go", &src.id, nil, "similar")
		requireViolation(t, err, sqlstateCheck, "skill_similarity_mappings_empty_iff_none")
	})
	t.Run("none with null target is accepted", func(t *testing.T) {
		insertMapping(ctx, t, pool, other.ID, "bash", "go", &src.id, nil, "none")
	})
	t.Run("none check applies on update", func(t *testing.T) {
		_, err := pool.Exec(ctx, `UPDATE skill_similarity_mappings SET relationship = 'equivalent' WHERE skill_id = $1`, other.ID)
		requireViolation(t, err, sqlstateCheck, "skill_similarity_mappings_empty_iff_none")
	})

	t.Run("construct in use cannot be deleted", func(t *testing.T) {
		insertMapping(ctx, t, pool, skill.ID, "bash", "go", &src.id, &dst.id, "similar")
		for _, id := range []int64{src.id, dst.id} {
			_, err := pool.Exec(ctx, `DELETE FROM constructs WHERE id = $1`, id)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != sqlstateRestrict {
				t.Fatalf("delete construct %d: expected restrict violation, got %v", id, err)
			}
		}
		// Deleting the mapping frees the target construct.
		if _, err := pool.Exec(ctx, `DELETE FROM skill_similarity_mappings WHERE skill_id = $1`, skill.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM constructs WHERE id = $1`, dst.id); err != nil {
			t.Fatalf("delete unused construct: %v", err)
		}
		// dst was deleted; recreate for later subtests.
		dst = mustConstruct(ctx, t, pool, "go.functions", "go")
	})

	t.Run("unique index treats NULL construct ids as equal", func(t *testing.T) {
		const key = "skill_similarity_mappings_key_uidx"
		// Duplicate empty mapping (same source, NULL target).
		insertMapping(ctx, t, pool, skill.ID, "bash", "python", &src.id, nil, "none")
		err := tryMapping(ctx, pool, skill.ID, "bash", "python", &src.id, nil, "none")
		requireViolation(t, err, sqlstateUnique, key)

		// Duplicate with both construct IDs set.
		insertMapping(ctx, t, pool, skill.ID, "bash", "go", &src.id, &dst.id, "similar")
		err = tryMapping(ctx, pool, skill.ID, "bash", "go", &src.id, &dst.id, "similar")
		requireViolation(t, err, sqlstateUnique, key)

		// Duplicate with NULL source construct.
		insertMapping(ctx, t, pool, skill.ID, "ruby", "go", nil, &dst.id, "similar")
		err = tryMapping(ctx, pool, skill.ID, "ruby", "go", nil, &dst.id, "partial")
		requireViolation(t, err, sqlstateUnique, key)

		// Different construct, language, direction or skill are separate rows.
		insertMapping(ctx, t, pool, skill.ID, "bash", "go", &src.id, &dst2.id, "similar")
		insertMapping(ctx, t, pool, skill.ID, "go", "bash", &dst.id, &src.id, "similar")
		insertMapping(ctx, t, pool, skill.ID, "ruby", "python", nil, nil, "none")
		insertMapping(ctx, t, pool, other.ID, "bash", "python", &src.id, nil, "none")
		// NULL and non-NULL source for the same target are distinct.
		insertMapping(ctx, t, pool, skill.ID, "bash", "go", nil, &dst.id, "similar")
	})

	t.Run("score checks are kept", func(t *testing.T) {
		scoreSkill := mustConcept(ctx, t, q, "prog.scores", "scores", pgtype.Int8{})
		insertMapping(ctx, t, pool, scoreSkill.ID, "bash", "go", &src.id, &dst.id, "similar")
		columns := map[string]string{
			"scores_purpose":     "skill_similarity_mappings_scores_purpose_range",
			"scores_syntax":      "skill_similarity_mappings_scores_syntax_range",
			"scores_semantics":   "skill_similarity_mappings_scores_semantics_range",
			"scores_behaviour":   "skill_similarity_mappings_scores_behaviour_range",
			"scores_memory":      "skill_similarity_mappings_scores_memory_range",
			"scores_type_system": "skill_similarity_mappings_scores_type_system_range",
			"scores_runtime":     "skill_similarity_mappings_scores_runtime_range",
			"overall_similarity": "skill_similarity_mappings_overall_range",
		}
		for col, constraint := range columns {
			for _, bad := range []string{"-0.001", "1.001"} {
				_, err := pool.Exec(ctx, `UPDATE skill_similarity_mappings SET `+col+` = `+bad+` WHERE skill_id = $1`, scoreSkill.ID)
				if err == nil {
					t.Errorf("%s = %s accepted", col, bad)
					continue
				}
				requireViolation(t, err, sqlstateCheck, constraint)
			}
			for _, ok := range []string{"0", "1"} {
				if _, err := pool.Exec(ctx, `UPDATE skill_similarity_mappings SET `+col+` = `+ok+` WHERE skill_id = $1`, scoreSkill.ID); err != nil {
					t.Errorf("%s = %s rejected: %v", col, ok, err)
				}
			}
		}
	})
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
		{"code with uppercase prefix", func(p *db.CreateConceptParams) { p.Code = "Other.x"; p.Slug = "x" }, sqlstateCheck, "programming_concepts_code_format"},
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
		}, sqlstateUnique, "programming_concepts_catalogue_level_slug_key"},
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
	bashFn := mustConstruct(ctx, t, pool, "bash.functions", "bash")
	goFn := mustConstruct(ctx, t, pool, "go.functions", "go")
	insertMapping(ctx, t, pool, leaf.ID, "bash", "go", &bashFn.id, &goFn.id, "similar")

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

// mappingParams returns valid insert parameters for a mapping between two
// languages. Construct IDs are NULL when the pgtype value is not Valid.
func mappingParams(skillID int64, srcLang, dstLang string, src, dst pgtype.Int8) db.CreateSimilarityMappingParams {
	return db.CreateSimilarityMappingParams{
		SkillID: skillID, SourceLanguage: srcLang, TargetLanguage: dstLang,
		SourceConstructID: src, TargetConstructID: dst,
		ScoresPurpose: 0.5, ScoresSyntax: 0.5, ScoresSemantics: 0.5, ScoresBehaviour: 0.5,
		ScoresMemory: 0.5, ScoresTypeSystem: 0.5, ScoresRuntime: 0.5, OverallSimilarity: 0.5,
		Relationship:   db.SimilarityRelationshipSimilar,
		LearningAction: db.LearningActionAdapt,
	}
}

// constructID wraps a construct's ID for a nullable column.
func constructID(c construct) pgtype.Int8 { return pgtype.Int8{Int64: c.id, Valid: true} }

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
		bashFn := mustConstruct(ctx, t, pool, "bash.functions", "bash")
		goFn := mustConstruct(ctx, t, pool, "go.functions", "go")
		insertMapping(ctx, t, pool, a.ID, "bash", "go", &bashFn.id, &goFn.id, "similar")
		err := tryMapping(ctx, pool, a.ID, "bash", "go", &bashFn.id, &goFn.id, "similar")
		requireViolation(t, err, sqlstateUnique, "skill_similarity_mappings_key_uidx")
		// The reverse direction is a separate row.
		insertMapping(ctx, t, pool, a.ID, "go", "bash", &goFn.id, &bashFn.id, "similar")
		if n := count(ctx, t, pool, `SELECT count(*) FROM skill_similarity_mappings`); n != 2 {
			t.Fatalf("rows = %d, want 2", n)
		}
	})
}
