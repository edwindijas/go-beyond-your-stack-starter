package concepts_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/repositories"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fixtureFile struct {
	Concepts []struct {
		Code   string `json:"code"`
		Slug   string `json:"slug"`
		Level  string `json:"level"`
		Parent string `json:"parent"`
	} `json:"concepts"`
	Mappings []struct {
		Skill        string     `json:"skill"`
		Source       string     `json:"source"`
		Target       string     `json:"target"`
		Scores       [7]float64 `json:"scores"`
		Overall      float64    `json:"overall"`
		Relationship string     `json:"relationship"`
		Action       string     `json:"action"`
	} `json:"mappings"`
}

// languageOf returns the language key of a construct code ("python.function" is "python").
func languageOf(code string) string {
	lang, _, _ := strings.Cut(code, ".")
	return lang
}

// loadFixture inserts testdata/fixture.json and returns concept IDs by code.
func loadFixture(ctx context.Context, t *testing.T, pool *pgxpool.Pool) map[string]int64 {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	ids := map[string]int64{}
	for _, c := range f.Concepts {
		var parent pgtype.Int8
		if c.Parent != "" {
			parent = pgtype.Int8{Int64: ids[c.Parent], Valid: true}
		}
		row, err := q.CreateConcept(ctx, newConcept(c.Code, c.Slug, db.ConceptLevel(c.Level), parent))
		if err != nil {
			t.Fatalf("fixture concept %s: %v", c.Code, err)
		}
		ids[c.Code] = row.ID
	}
	constructs := map[string]construct{}
	constructFor := func(code string) pgtype.Int8 {
		c, ok := constructs[code]
		if !ok {
			c = mustConstruct(ctx, t, pool, code, languageOf(code))
			constructs[code] = c
		}
		return constructID(c)
	}
	for _, m := range f.Mappings {
		s := m.Scores
		_, err := q.CreateSimilarityMapping(ctx, db.CreateSimilarityMappingParams{
			SkillID: ids[m.Skill], SourceLanguage: languageOf(m.Source), TargetLanguage: languageOf(m.Target),
			SourceConstructID: constructFor(m.Source), TargetConstructID: constructFor(m.Target),
			ScoresPurpose: s[0], ScoresSyntax: s[1], ScoresSemantics: s[2], ScoresBehaviour: s[3],
			ScoresMemory: s[4], ScoresTypeSystem: s[5], ScoresRuntime: s[6],
			OverallSimilarity: m.Overall,
			Relationship:      db.SimilarityRelationship(m.Relationship),
			LearningAction:    db.LearningAction(m.Action),
		})
		if err != nil {
			t.Fatalf("fixture mapping %s %s->%s: %v", m.Skill, m.Source, m.Target, err)
		}
	}
	return ids
}

func conceptCodes(rows []db.ProgrammingConcept) []string {
	out := []string{}
	for _, r := range rows {
		out = append(out, r.Code)
	}
	return out
}

func TestConceptCRUD(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := repositories.NewConceptsRepository(pool)

	newC := func(code, slug string, parent *string) repositories.Concept {
		return repositories.Concept{
			ID: code, Name: "Name " + slug, Slug: slug, Description: "About " + slug,
			Level: "basic", Category: "core", ParentID: parent,
		}
	}
	root := "prog.root"
	if err := repo.ReplaceConcept(ctx, newC(root, "root", nil)); err != nil {
		t.Fatalf("create root: %v", err)
	}
	if err := repo.ReplaceConcept(ctx, newC("prog.root.kid", "kid", &root)); err != nil {
		t.Fatalf("create kid: %v", err)
	}

	got, err := repo.GetConcept(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Name root" || got.ParentID != nil || !slices.Equal(got.SubConcepts, []string{"prog.root.kid"}) {
		t.Errorf("unexpected root: %+v", got)
	}
	if got.Prerequisites == nil || got.Tags == nil || got.LearningObjectives == nil || got.RelatedConcepts == nil {
		t.Errorf("slices must be non-nil: %+v", got)
	}

	t.Run("update replaces links", func(t *testing.T) {
		u := newC(root, "root", nil)
		u.Name = "Renamed"
		u.Level = "advanced"
		u.Prerequisites = []string{"prog.root.kid"}
		u.RelatedConcepts = []string{"prog.root.kid"}
		u.LearningObjectives = []string{"first", "second"}
		u.Tags = []string{"alpha", "beta"}
		if err := repo.ReplaceConcept(ctx, u); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetConcept(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		if got.Name != "Renamed" || got.Level != "advanced" ||
			!slices.Equal(got.LearningObjectives, []string{"first", "second"}) ||
			!slices.Equal(got.Tags, []string{"alpha", "beta"}) ||
			!slices.Equal(got.Prerequisites, []string{"prog.root.kid"}) {
			t.Errorf("unexpected after update: %+v", got)
		}
		kid, _ := repo.GetConcept(ctx, "prog.root.kid")
		if !slices.Equal(kid.RelatedConcepts, []string{root}) {
			t.Errorf("related link must be symmetric, kid has %v", kid.RelatedConcepts)
		}
		u.Prerequisites, u.RelatedConcepts, u.LearningObjectives, u.Tags = nil, nil, []string{"only"}, []string{"beta"}
		if err := repo.ReplaceConcept(ctx, u); err != nil {
			t.Fatal(err)
		}
		got, _ = repo.GetConcept(ctx, root)
		if len(got.Prerequisites) != 0 || len(got.RelatedConcepts) != 0 ||
			!slices.Equal(got.LearningObjectives, []string{"only"}) || !slices.Equal(got.Tags, []string{"beta"}) {
			t.Errorf("links not replaced: %+v", got)
		}
		kid, _ = repo.GetConcept(ctx, "prog.root.kid")
		if len(kid.RelatedConcepts) != 0 {
			t.Errorf("reverse related row remains: %v", kid.RelatedConcepts)
		}
	})

	t.Run("errors", func(t *testing.T) {
		if _, err := repo.GetConcept(ctx, "prog.missing"); !errors.Is(err, repositories.ErrNotFound) {
			t.Errorf("get missing: %v", err)
		}
		changed := newC(root, "other-slug", nil)
		if err := repo.ReplaceConcept(ctx, changed); !errors.Is(err, repositories.ErrInvalid) {
			t.Errorf("slug change: %v", err)
		}
		bad := newC("prog.bad-level", "bad-level", nil)
		bad.Level = "expert"
		if err := repo.ReplaceConcept(ctx, bad); !errors.Is(err, repositories.ErrInvalid) {
			t.Errorf("bad level: %v", err)
		}
		// The kid is basic with slug "kid", so another basic "kid" clashes.
		clash := newC("prog.clash.kid", "kid", nil)
		if err := repo.ReplaceConcept(ctx, clash); !errors.Is(err, repositories.ErrDuplicate) {
			t.Errorf("duplicate level+slug: %v", err)
		}
		if err := repo.DeleteConcept(ctx, "prog.missing"); !errors.Is(err, repositories.ErrNotFound) {
			t.Errorf("delete missing: %v", err)
		}
	})

	t.Run("delete", func(t *testing.T) {
		// ON DELETE RESTRICT reports SQLSTATE 23001; it must map to ErrHasChildren.
		if err := repo.DeleteConcept(ctx, root); !errors.Is(err, repositories.ErrHasChildren) {
			t.Fatalf("delete parent with child: %v", err)
		}
		if err := repo.DeleteConcept(ctx, "prog.root.kid"); err != nil {
			t.Fatalf("delete child: %v", err)
		}
		if err := repo.DeleteConcept(ctx, root); err != nil {
			t.Fatalf("delete parent: %v", err)
		}
		if _, err := repo.GetConcept(ctx, root); !errors.Is(err, repositories.ErrNotFound) {
			t.Errorf("get after delete: %v", err)
		}
	})
}

func TestRelatedConceptsSymmetric(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	ids := loadFixture(ctx, t, pool)
	a, b := ids["prog.root"], ids["prog.other"]

	if err := q.AddRelatedConcept(ctx, db.AddRelatedConceptParams{ConceptID: a, RelatedConceptID: b}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddRelatedConcept(ctx, db.AddRelatedConceptParams{ConceptID: b, RelatedConceptID: a}); err != nil {
		t.Fatalf("re-adding in reverse must be a no-op: %v", err)
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM concept_related_concepts`); n != 2 {
		t.Fatalf("want rows (a,b) and (b,a), got %d rows", n)
	}
	for _, p := range [][2]int64{{a, b}, {b, a}} {
		if n := count(ctx, t, pool, `SELECT count(*) FROM concept_related_concepts WHERE concept_id=$1 AND related_concept_id=$2`, p[0], p[1]); n != 1 {
			t.Errorf("missing row %v", p)
		}
	}
	fromB, err := q.ListRelatedConcepts(ctx, b)
	if err != nil || !slices.Equal(conceptCodes(fromB), []string{"prog.root"}) {
		t.Errorf("related of b: %v %v", conceptCodes(fromB), err)
	}
	rows, err := q.RemoveRelatedConcept(ctx, db.RemoveRelatedConceptParams{ConceptID: b, RelatedConceptID: a})
	if err != nil || rows != 2 {
		t.Fatalf("remove: rows=%d err=%v", rows, err)
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM concept_related_concepts`); n != 0 {
		t.Errorf("both rows must be gone, %d left", n)
	}
}

func objectives(ctx context.Context, t *testing.T, q *db.Queries, id int64) []string {
	t.Helper()
	rows, err := q.ListConceptLearningObjectives(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, r := range rows {
		out = append(out, r.Objective)
	}
	return out
}

func TestObjectiveOrdering(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	ids := loadFixture(ctx, t, pool)
	id := ids["prog.root"]

	var added []db.ConceptLearningObjective
	for _, o := range []string{"one", "two", "three"} {
		row, err := q.AddConceptLearningObjective(ctx, db.AddConceptLearningObjectiveParams{ConceptID: id, Objective: o})
		if err != nil {
			t.Fatal(err)
		}
		added = append(added, row)
	}
	for i, row := range added {
		if int(row.Position) != i {
			t.Errorf("objective %q position %d, want %d", row.Objective, row.Position, i)
		}
	}
	if got := objectives(ctx, t, q, id); !slices.Equal(got, []string{"one", "two", "three"}) {
		t.Fatalf("order: %v", got)
	}

	// Swap positions 0 and 1 in one transaction. The unique constraint on
	// (concept_id, position) is deferred, so the intermediate state is allowed.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	qt := q.WithTx(tx)
	if _, err := qt.UpdateConceptLearningObjective(ctx, db.UpdateConceptLearningObjectiveParams{ID: added[0].ID, Objective: "one", Position: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := qt.UpdateConceptLearningObjective(ctx, db.UpdateConceptLearningObjectiveParams{ID: added[1].ID, Objective: "two", Position: 0}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("swap commit: %v", err)
	}
	if got := objectives(ctx, t, q, id); !slices.Equal(got, []string{"two", "one", "three"}) {
		t.Errorf("after swap: %v", got)
	}

	// Bulk insert keeps array order.
	other := ids["prog.other"]
	want := []string{"z last alphabetically first", "m", "a"}
	if err := q.AddConceptLearningObjectives(ctx, db.AddConceptLearningObjectivesParams{ConceptID: other, Objectives: want}); err != nil {
		t.Fatal(err)
	}
	if got := objectives(ctx, t, q, other); !slices.Equal(got, want) {
		t.Errorf("bulk order: %v", got)
	}
}

func TestTagQueries(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	ids := loadFixture(ctx, t, pool)
	a, b := ids["prog.root"], ids["prog.other"]

	t1, err := q.UpsertTag(ctx, "loops")
	if err != nil {
		t.Fatal(err)
	}
	t2, err := q.UpsertTag(ctx, "loops")
	if err != nil || t1.ID != t2.ID {
		t.Fatalf("upsert must be idempotent: %v %v %v", t1, t2, err)
	}
	if err := q.AddTagToConcept(ctx, db.AddTagToConceptParams{ConceptID: a, TagID: t1.ID}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddTagToConcept(ctx, db.AddTagToConceptParams{ConceptID: a, TagID: t1.ID}); err != nil {
		t.Fatalf("duplicate add must be a no-op: %v", err)
	}
	if err := q.AddTagsToConceptByName(ctx, db.AddTagsToConceptByNameParams{ConceptID: a, Names: []string{"zeta", "alpha", "alpha", "loops"}}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddTagsToConceptByName(ctx, db.AddTagsToConceptByNameParams{ConceptID: b, Names: []string{"alpha"}}); err != nil {
		t.Fatal(err)
	}

	tags, err := q.ListConceptTags(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tg := range tags {
		names = append(names, tg.Name)
	}
	if !slices.Equal(names, []string{"alpha", "loops", "zeta"}) {
		t.Errorf("tags of a: %v", names)
	}
	byTag, err := q.ListConceptsByTag(ctx, "alpha")
	if err != nil || !slices.Equal(conceptCodes(byTag), []string{"prog.root", "prog.other"}) {
		t.Errorf("by tag alpha: %v %v", conceptCodes(byTag), err)
	}
	if byTag, err = q.ListConceptsByTag(ctx, "unknown"); err != nil || len(byTag) != 0 {
		t.Errorf("unknown tag: %v %v", byTag, err)
	}
	rows, err := q.RemoveTagFromConcept(ctx, db.RemoveTagFromConceptParams{ConceptID: a, TagID: t1.ID})
	if err != nil || rows != 1 {
		t.Fatalf("remove: %d %v", rows, err)
	}
	if byTag, _ = q.ListConceptsByTag(ctx, "loops"); len(byTag) != 0 {
		t.Errorf("loops should have no concepts: %v", conceptCodes(byTag))
	}
}

func TestConceptHierarchy(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	ids := loadFixture(ctx, t, pool)

	type node struct {
		code  string
		depth int32
	}
	run := func(root string, depth int32) []node {
		t.Helper()
		rows, err := q.GetConceptHierarchy(ctx, db.GetConceptHierarchyParams{RootID: ids[root], MaxDepth: depth})
		if err != nil {
			t.Fatal(err)
		}
		out := []node{}
		for _, r := range rows {
			if len(r.Path) != int(r.Depth)+1 || r.Path[len(r.Path)-1] != r.ID || r.Path[0] != ids[root] {
				t.Errorf("bad path for %s: %v depth %d", r.Code, r.Path, r.Depth)
			}
			out = append(out, node{r.Code, r.Depth})
		}
		return out
	}

	// Depth-first: the grandchild follows its parent, before the next sibling.
	full := []node{{"prog.root", 0}, {"prog.root.child-a", 1}, {"prog.root.child-a.grand", 2}, {"prog.root.child-b", 1}}
	if got := run("prog.root", 5); !reflect.DeepEqual(got, full) {
		t.Errorf("full: %v", got)
	}
	if got := run("prog.root", 1); !reflect.DeepEqual(got, []node{{"prog.root", 0}, {"prog.root.child-a", 1}, {"prog.root.child-b", 1}}) {
		t.Errorf("depth 1: %v", got)
	}
	if got := run("prog.root", 0); !reflect.DeepEqual(got, []node{{"prog.root", 0}}) {
		t.Errorf("depth 0: %v", got)
	}
	if got := run("prog.root.child-a", 5); !reflect.DeepEqual(got, []node{{"prog.root.child-a", 0}, {"prog.root.child-a.grand", 1}}) {
		t.Errorf("subtree: %v", got)
	}

	children, err := q.ListChildConcepts(ctx, ids["prog.root"])
	if err != nil || !slices.Equal(conceptCodes(children), []string{"prog.root.child-a", "prog.root.child-b"}) {
		t.Errorf("children: %v %v", conceptCodes(children), err)
	}

	repo := repositories.NewConceptsRepository(pool)
	nodes, err := repo.GetHierarchy(ctx, "prog.root", 1)
	if err != nil || len(nodes) != 3 || nodes[0].ParentID != nil || nodes[1].ParentID == nil || *nodes[1].ParentID != "prog.root" {
		t.Errorf("repo hierarchy: %+v %v", nodes, err)
	}
	if _, err := repo.GetHierarchy(ctx, "prog.missing", 1); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("missing root: %v", err)
	}
}

func TestGetConceptDetail(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	ids := loadFixture(ctx, t, pool)
	root, other, childA := ids["prog.root"], ids["prog.other"], ids["prog.root.child-a"]

	if err := q.AddConceptPrerequisite(ctx, db.AddConceptPrerequisiteParams{ConceptID: childA, PrerequisiteConceptID: other}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddConceptPrerequisite(ctx, db.AddConceptPrerequisiteParams{ConceptID: childA, PrerequisiteConceptID: root}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddRelatedConcept(ctx, db.AddRelatedConceptParams{ConceptID: childA, RelatedConceptID: other}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddConceptLearningObjectives(ctx, db.AddConceptLearningObjectivesParams{ConceptID: childA, Objectives: []string{"second-sorted-first", "a-first"}}); err != nil {
		t.Fatal(err)
	}
	if err := q.AddTagsToConceptByName(ctx, db.AddTagsToConceptByNameParams{ConceptID: childA, Names: []string{"tag-b", "tag-a"}}); err != nil {
		t.Fatal(err)
	}

	d, err := q.GetConceptDetailByCode(ctx, "prog.root.child-a")
	if err != nil {
		t.Fatal(err)
	}
	if !d.ParentCode.Valid || d.ParentCode.String != "prog.root" {
		t.Errorf("parent: %+v", d.ParentCode)
	}
	checks := []struct {
		name      string
		got, want []string
	}{
		{"prerequisites", d.Prerequisites, []string{"prog.other", "prog.root"}},
		{"objectives", d.LearningObjectives, []string{"second-sorted-first", "a-first"}},
		{"sub_concepts", d.SubConcepts, []string{"prog.root.child-a.grand"}},
		{"related", d.RelatedConcepts, []string{"prog.other"}},
		{"tags", d.Tags, []string{"tag-a", "tag-b"}},
	}
	for _, c := range checks {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}

	// A concept with no relations returns empty, non-nil slices and no parent.
	leaf, err := q.GetConceptDetailByCode(ctx, "prog.other")
	if err != nil {
		t.Fatal(err)
	}
	if leaf.ParentCode.Valid {
		t.Errorf("root concept has parent %v", leaf.ParentCode)
	}
	// prog.other is related to child-a (symmetric) and a prerequisite of it,
	// but has no objectives, tags or sub concepts.
	for name, s := range map[string][]string{"objectives": leaf.LearningObjectives, "sub_concepts": leaf.SubConcepts, "tags": leaf.Tags, "prerequisites": leaf.Prerequisites} {
		if s == nil || len(s) != 0 {
			t.Errorf("%s: want empty non-nil, got %#v", name, s)
		}
	}

	repo := repositories.NewConceptsRepository(pool)
	rc, err := repo.GetConcept(ctx, "prog.root.child-a.grand")
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string][]string{"objectives": rc.LearningObjectives, "sub_concepts": rc.SubConcepts, "tags": rc.Tags, "prerequisites": rc.Prerequisites, "related": rc.RelatedConcepts} {
		if s == nil || len(s) != 0 {
			t.Errorf("repo %s: want empty non-nil, got %#v", name, s)
		}
	}
	if _, err := q.GetConceptDetailByCode(ctx, "prog.missing"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("missing: %v", err)
	}
}

// constructCodes returns every construct code by ID.
func constructCodes(ctx context.Context, t *testing.T, pool *pgxpool.Pool) map[int64]string {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT id, code FROM constructs`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id int64
		var code string
		if err := rows.Scan(&id, &code); err != nil {
			t.Fatal(err)
		}
		out[id] = code
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func requireScores(t *testing.T, m db.SkillSimilarityMapping) {
	t.Helper()
	for name, v := range map[string]float64{
		"purpose": m.ScoresPurpose, "syntax": m.ScoresSyntax, "semantics": m.ScoresSemantics,
		"behaviour": m.ScoresBehaviour, "memory": m.ScoresMemory, "type_system": m.ScoresTypeSystem,
		"runtime": m.ScoresRuntime,
	} {
		if v <= 0 {
			t.Errorf("mapping %s->%s: score %s not populated (%v)", m.SourceLanguage, m.TargetLanguage, name, v)
		}
	}
}

func TestSimilarityMappingQueries(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	q := db.New(pool)
	ids := loadFixture(ctx, t, pool)

	codes := constructCodes(ctx, t, pool)
	pairs := func(rows []db.SkillSimilarityMapping) []string {
		out := []string{}
		for _, r := range rows {
			requireScores(t, r)
			out = append(out, codes[r.SourceConstructID.Int64]+">"+codes[r.TargetConstructID.Int64])
		}
		return out
	}
	filterPairs := func(rows []db.FilterSimilarityMappingsRow) []string {
		out := []string{}
		for _, r := range rows {
			out = append(out, r.SourceCode.String+">"+r.TargetCode.String)
		}
		return out
	}

	byID, err := q.ListSimilarityMappingsBySkill(ctx, ids["prog.root"])
	if err != nil || !slices.Equal(pairs(byID), []string{"python.function>go.function", "python.function>rust.function"}) {
		t.Errorf("by skill: %v %v", pairs(byID), err)
	}
	byCode, err := q.ListSimilarityMappingsBySkillCode(ctx, "prog.root")
	if err != nil || !slices.Equal(pairs(byCode), pairs(byID)) {
		t.Errorf("by skill code: %v %v", pairs(byCode), err)
	}
	bySource, err := q.ListSimilarityMappingsBySource(ctx, "python.function")
	if err != nil || len(bySource) != 2 {
		t.Errorf("by source: %v %v", pairs(bySource), err)
	}
	byTarget, err := q.ListSimilarityMappingsByTarget(ctx, "go.struct")
	if err != nil || !slices.Equal(pairs(byTarget), []string{"java.class>go.struct", "python.class>go.struct"}) {
		t.Errorf("by target: %v %v", pairs(byTarget), err)
	}
	between, err := q.ListSimilarityMappingsBetween(ctx, db.ListSimilarityMappingsBetweenParams{SourceCode: "python.function", TargetCode: "rust.function"})
	if err != nil || !slices.Equal(pairs(between), []string{"python.function>rust.function"}) {
		t.Errorf("between: %v %v", pairs(between), err)
	}
	got, err := q.GetSimilarityMapping(ctx, between[0].ID)
	if err != nil || got.ID != between[0].ID {
		t.Errorf("get: %v %v", got, err)
	}
	requireScores(t, got)

	// The seven scores keep their own columns.
	first := byID[0]
	if first.ScoresPurpose != 0.91 || first.ScoresRuntime != 0.37 || first.ScoresMemory != 0.55 {
		t.Errorf("score columns mixed up: %+v", first)
	}

	filter := func(p db.FilterSimilarityMappingsParams) []string {
		t.Helper()
		p.PageSize = 100
		rows, err := q.FilterSimilarityMappings(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		return filterPairs(rows)
	}
	min := 0.5
	if got := filter(db.FilterSimilarityMappingsParams{MinOverall: &min}); !slices.Equal(got, []string{"python.function>go.function", "python.function>rust.function"}) {
		t.Errorf("min_overall: %v", got)
	}
	rel := db.NullSimilarityRelationship{SimilarityRelationship: db.SimilarityRelationshipPartial, Valid: true}
	if got := filter(db.FilterSimilarityMappingsParams{Relationship: rel}); !slices.Equal(got, []string{"python.class>go.struct"}) {
		t.Errorf("relationship: %v", got)
	}
	low := 0.2
	if got := filter(db.FilterSimilarityMappingsParams{Relationship: rel, MinOverall: &low}); !slices.Equal(got, []string{"python.class>go.struct"}) {
		t.Errorf("relationship+min: %v", got)
	}
	high := 0.5
	if got := filter(db.FilterSimilarityMappingsParams{Relationship: rel, MinOverall: &high}); len(got) != 0 {
		t.Errorf("relationship+high min should be empty: %v", got)
	}
	if got := filter(db.FilterSimilarityMappingsParams{SkillID: pgtype.Int8{Int64: ids["prog.other"], Valid: true}}); !slices.Equal(got, []string{"python.class>go.struct", "java.class>go.struct"}) {
		t.Errorf("skill filter ordered by overall desc: %v", got)
	}
	rows, err := q.FilterSimilarityMappings(ctx, db.FilterSimilarityMappingsParams{PageSize: 1, PageOffset: 1})
	if err != nil || len(rows) != 1 || rows[0].SourceCode.String != "python.function" || rows[0].TargetCode.String != "rust.function" {
		t.Errorf("paging: %v %v", rows, err)
	}

	repo := repositories.NewConceptsRepository(pool)
	mm := 0.5
	list, err := repo.ListSimilarity(ctx, repositories.SimilarityFilter{Target: "go.function", MinOverall: &mm})
	if err != nil || len(list) != 1 || list[0].SkillID != "prog.root" || list[0].Scores.Purpose != 0.91 {
		t.Errorf("repo list: %+v %v", list, err)
	}
	if len(list) == 1 && (list[0].Source == nil || *list[0].Source != "python.function" || list[0].Target == nil || *list[0].Target != "go.function" ||
		list[0].SourceLanguage != "python" || list[0].TargetLanguage != "go") {
		t.Errorf("repo list codes: %+v", list[0])
	}
	if _, err := repo.ListSimilarity(ctx, repositories.SimilarityFilter{Relationship: "bogus"}); !errors.Is(err, repositories.ErrInvalid) {
		t.Errorf("bogus relationship: %v", err)
	}
}
