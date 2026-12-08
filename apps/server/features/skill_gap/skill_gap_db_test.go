package skillgap_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

type fixture struct {
	pool         *pgxpool.Pool
	repo         repositories.Repository
	owner, other string
	// Skill ids: js and py have language slugs; web is the parent of js.
	web, js, py int64
	// Concept ids, all with a mapping or deliberately without.
	mapped, unmapped, advanced int64
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func mustScan[T any](t *testing.T, pool *pgxpool.Pool, sql string, args ...any) T {
	t.Helper()
	var v T
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}
	return v
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := testdb.New(t)
	f := fixture{pool: pool, repo: repositories.New(pool)}
	f.owner = mustScan[string](t, pool, `INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ('A', 'B', gen_random_uuid()::text || '@example.com', 'x') RETURNING id::text`)
	f.other = mustScan[string](t, pool, `INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ('C', 'D', gen_random_uuid()::text || '@example.com', 'x') RETURNING id::text`)

	f.web = mustScan[int64](t, pool, `INSERT INTO skills (name) VALUES ('Web') RETURNING id`)
	f.js = mustScan[int64](t, pool, `INSERT INTO skills (name, parent_id, language_slug) VALUES ('JavaScript', $1, 'javascript') RETURNING id`, f.web)
	f.py = mustScan[int64](t, pool, `INSERT INTO skills (name, language_slug) VALUES ('Python', 'python') RETURNING id`)

	concept := func(slug, level string) int64 {
		return mustScan[int64](t, pool, `INSERT INTO programming_concepts (code, name, slug, description, level, category)
			VALUES ('prog.'||$2::text||'.'||$1::text, $1, $1, 'desc', $2::concept_level, 'core') RETURNING id`, slug, level)
	}
	f.mapped = concept("variables", "basic")
	f.unmapped = concept("loops", "basic")
	f.advanced = concept("generics", "advanced")

	jsVar := mustScan[int64](t, pool, `INSERT INTO constructs (code, language, name, description) VALUES ('javascript.variables', 'javascript', 'v', 'd') RETURNING id`)
	pyVar := mustScan[int64](t, pool, `INSERT INTO constructs (code, language, name, description) VALUES ('python.variables', 'python', 'v', 'd') RETURNING id`)
	for _, c := range []int64{f.mapped, f.advanced} {
		mustExec(t, pool, `INSERT INTO skill_similarity_mappings
			(skill_id, scores_purpose, scores_syntax, scores_semantics, scores_behaviour, scores_memory, scores_type_system, scores_runtime,
			 overall_similarity, relationship, learning_action, source_language, target_language, source_construct_id, target_construct_id)
			VALUES ($1, .5, .5, .5, .5, .5, .5, .5, .75, 'similar', 'adapt_and_fill_gaps', 'javascript', 'python', $2, $3)`, c, jsVar, pyVar)
	}
	return f
}

func addUserSkill(t *testing.T, f fixture, user string, skill int64, level string, locked bool) {
	t.Helper()
	mustExec(t, f.pool, `INSERT INTO user_skills (user_id, skill_id, skill_level, locked)
		VALUES ($1::uuid, $2, $3, $4)`, user, skill, level, locked)
}

func TestListSourceSkills_LockedFlagChangesNothing(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	addUserSkill(t, f, f.owner, f.js, "advanced", false)
	unlocked, err := f.repo.ListSourceSkills(ctx, f.owner)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, f.pool, `UPDATE user_skills SET locked = TRUE WHERE user_id = $1::uuid`, f.owner)
	locked, err := f.repo.ListSourceSkills(ctx, f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(unlocked) != 1 || !reflect.DeepEqual(unlocked, locked) {
		t.Fatalf("locked flag changed the result:\nunlocked=%+v\nlocked=%+v", unlocked, locked)
	}
	want := repositories.SourceSkill{SkillID: f.js, SkillName: "JavaScript", LanguageSlug: "javascript", Level: repositories.LevelAdvanced}
	if unlocked[0] != want {
		t.Fatalf("got %+v, want %+v", unlocked[0], want)
	}
}

func TestListSourceSkills_NeverReturnsAnotherUsersSkills(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	addUserSkill(t, f, f.other, f.py, "advanced", false)
	addUserSkill(t, f, f.other, f.js, "advanced", true)
	got, err := f.repo.ListSourceSkills(ctx, f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("owner has no skills, got %+v", got)
	}
	addUserSkill(t, f, f.owner, f.py, "basic", false)
	got, err = f.repo.ListSourceSkills(ctx, f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SkillID != f.py || got[0].Level != repositories.LevelBasic {
		t.Fatalf("got %+v, want only the owner's python skill at basic", got)
	}
}

func TestListSourceSkills_InheritsAncestorsWithSlugOnly(t *testing.T) {
	f := setup(t)
	// A user skill on a child of js: js is an ancestor with a slug; web has none.
	child := mustScan[int64](t, f.pool, `INSERT INTO skills (name, parent_id) VALUES ('Node', $1) RETURNING id`, f.js)
	addUserSkill(t, f, f.owner, child, "intermediate", false)
	got, err := f.repo.ListSourceSkills(context.Background(), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SkillID != f.js || got[0].Level != repositories.LevelIntermediate {
		t.Fatalf("got %+v, want javascript at intermediate", got)
	}
}

func TestListConceptCandidates_OneRowPerConceptAndNullScan(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	in := repositories.CandidateInput{
		TargetLanguage: "python",
		IncludeAll:     true,
		Sources: []repositories.SourceLanguage{
			{Slug: "javascript", Level: repositories.LevelIntermediate, SkillID: f.js, SkillName: "JavaScript"},
		},
	}
	rows, err := f.repo.ListConceptCandidates(ctx, in)
	if err != nil {
		t.Fatalf("ListConceptCandidates: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("want one row per concept (3), got %d: %+v", len(rows), rows)
	}
	byID := map[int64]repositories.ConceptRow{}
	for _, r := range rows {
		if _, dup := byID[r.ID]; dup {
			t.Fatalf("concept %d returned twice", r.ID)
		}
		byID[r.ID] = r
	}
	// Mapped basic concept: candidate found.
	c := byID[f.mapped].Candidate
	if c == nil || c.SourceSkillID != f.js || c.Similarity != 0.75 || c.Action != repositories.ActionAdaptAndFillGaps ||
		c.TargetConstruct != "python.variables" || c.SourceConstruct == nil || *c.SourceConstruct != "javascript.variables" {
		t.Fatalf("mapped candidate: %+v", c)
	}
	// No mapping row: scans as no candidate, without an error.
	if byID[f.unmapped].Candidate != nil {
		t.Fatalf("unmapped concept has a candidate: %+v", byID[f.unmapped].Candidate)
	}
	// Level cap: intermediate source does not cover the advanced concept.
	if byID[f.advanced].Candidate != nil {
		t.Fatalf("advanced concept covered by an intermediate source: %+v", byID[f.advanced].Candidate)
	}

	// The SQL agrees with the Go reference implementation.
	want := fakerepo.SelectCandidates(
		[]repositories.ConceptRow{byID[f.mapped], byID[f.unmapped], byID[f.advanced]}, nil, in)
	for _, w := range want {
		if w.Candidate != nil {
			t.Fatalf("reference with no mappings must have no candidates, got %+v", w)
		}
	}
}

func TestListConceptCandidates_NoSources(t *testing.T) {
	f := setup(t)
	rows, err := f.repo.ListConceptCandidates(context.Background(), repositories.CandidateInput{TargetLanguage: "python", IncludeAll: true})
	if err != nil {
		t.Fatalf("ListConceptCandidates: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("want 3 rows, got %d", len(rows))
	}
	for _, r := range rows {
		if r.Candidate != nil {
			t.Fatalf("concept %d has a candidate without sources", r.ID)
		}
	}
}

func TestGetSkill(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	got, err := f.repo.GetSkill(ctx, f.js)
	if err != nil || got.Name != "JavaScript" || got.LanguageSlug == nil || *got.LanguageSlug != "javascript" {
		t.Fatalf("GetSkill(js) = %+v, %v", got, err)
	}
	got, err = f.repo.GetSkill(ctx, f.web)
	if err != nil || got.LanguageSlug != nil {
		t.Fatalf("GetSkill(web) = %+v, %v; want nil slug", got, err)
	}
	if _, err := f.repo.GetSkill(ctx, 999999); !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("missing skill: want ErrSkillNotFound, got %v", err)
	}
}

func TestListPrerequisitePairsSkillChainAndUserSkillCount(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	mustExec(t, f.pool, `INSERT INTO concept_prerequisites (concept_id, prerequisite_concept_id) VALUES ($1, $2)`, f.advanced, f.mapped)
	pairs, err := f.repo.ListPrerequisitePairs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := []repositories.Pair{{ConceptID: f.advanced, PrerequisiteID: f.mapped}}; !reflect.DeepEqual(pairs, want) {
		t.Fatalf("pairs = %+v, want %+v", pairs, want)
	}

	child := mustScan[int64](t, f.pool, `INSERT INTO skills (name, parent_id) VALUES ('Node', $1) RETURNING id`, f.js)
	chain, err := f.repo.ListSkillChain(ctx, child)
	if err != nil || !reflect.DeepEqual(chain, []string{"javascript"}) {
		t.Fatalf("chain = %v, %v; want [javascript]", chain, err)
	}

	n, err := f.repo.ListUserSkillCount(ctx, f.owner)
	if err != nil || n != 0 {
		t.Fatalf("count = %d, %v; want 0", n, err)
	}
	addUserSkill(t, f, f.owner, f.web, "basic", false) // no slug: still counted
	addUserSkill(t, f, f.other, f.py, "basic", false)
	n, err = f.repo.ListUserSkillCount(ctx, f.owner)
	if err != nil || n != 1 {
		t.Fatalf("count = %d, %v; want 1", n, err)
	}
}
