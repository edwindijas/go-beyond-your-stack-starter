package concepts_test

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/repositories"
	"github.com/jackc/pgx/v5/pgtype"
)

// catalogueRoot is the real catalogue, relative to this package. The test
// reads it with the catalogue package (a test-only import, as design section
// 12 prescribes) and is skipped when the directory is missing.
const (
	catalogueRoot = "../../data/programming"
	langsPath     = "../../data/lang/skills.json"
	registryPath  = "../../data/lang/constructs.json"
)

// Expected totals for the delivered catalogue (acceptance criterion A11).
const (
	wantConcepts      = 391
	wantPrerequisites = 515
	wantRelated       = 588
	wantObjectives    = 785
	wantTags          = 536
	wantMappings      = 38853 // mappings with a source and a target; Empty_Mappings and null sources come on top
)

// TestCatalogueLoadsIntoSchema loads the whole catalogue in two passes: all
// concepts parent-first without links, then every concept again with its
// links through ReplaceConcept, then the non-null mappings.
func TestCatalogueLoadsIntoSchema(t *testing.T) {
	if _, err := os.Stat(catalogueRoot); err != nil {
		t.Skipf("catalogue data not available: %v", err)
	}
	entries, issues := catalogue.Load(catalogueRoot)
	for _, is := range issues {
		if is.IsError() { // warnings: transitional defaults until the backfill
			t.Fatalf("catalogue has load issues, first: %+v", is)
		}
	}

	pool := testdb.New(t)
	ctx := context.Background()
	repo := repositories.NewConceptsRepository(pool)

	byCode := make(map[string]catalogue.Concept, len(entries))
	for _, e := range entries {
		byCode[e.Concept.ID] = e.Concept
	}
	// Order by depth so a parent is always inserted before its children.
	depth := func(c catalogue.Concept) int {
		n := 0
		for c.ParentID != nil {
			c = byCode[*c.ParentID]
			n++
			if n > len(byCode) {
				t.Fatalf("parent cycle at %s", c.ID)
			}
		}
		return n
	}
	ordered := make([]catalogue.Concept, 0, len(entries))
	for _, e := range entries {
		ordered = append(ordered, e.Concept)
	}
	sort.SliceStable(ordered, func(i, j int) bool { return depth(ordered[i]) < depth(ordered[j]) })

	toRepo := func(c catalogue.Concept, links bool) repositories.Concept {
		rc := repositories.Concept{
			ID: c.ID, Name: c.Name, Slug: c.Slug, Description: c.Description,
			Level: c.Level, Category: c.Category, ParentID: c.ParentID,
		}
		if links {
			rc.Prerequisites = c.Prerequisites
			rc.LearningObjectives = c.LearningObjectives
			rc.RelatedConcepts = c.RelatedConcepts
			rc.Tags = c.Tags
		}
		return rc
	}

	// Pass 1: concept rows, parent-first.
	for _, c := range ordered {
		if err := repo.ReplaceConcept(ctx, toRepo(c, false)); err != nil {
			t.Fatalf("pass 1 %s: %v", c.ID, err)
		}
	}
	// Pass 2: links, objectives and tags, now that every concept exists.
	for _, c := range ordered {
		if err := repo.ReplaceConcept(ctx, toRepo(c, true)); err != nil {
			t.Fatalf("pass 2 %s: %v", c.ID, err)
		}
	}

	// Constructs: the registry is loaded first so mappings can point at them.
	q := db.New(pool)
	langs, issues := catalogue.LoadLanguages(langsPath)
	if len(issues) > 0 {
		t.Fatalf("languages: %+v", issues[0])
	}
	reg, issues := catalogue.LoadRegistry(registryPath, langs)
	if len(issues) > 0 {
		t.Fatalf("registry: %+v", issues[0])
	}
	var in db.UpsertConstructsParams
	for lang, list := range reg {
		for _, c := range list {
			in.Codes = append(in.Codes, c.ID)
			in.Languages = append(in.Languages, lang)
			in.Names = append(in.Names, c.Name)
			in.Descriptions = append(in.Descriptions, c.Description)
		}
	}
	rows, err := q.UpsertConstructs(ctx, in)
	if err != nil {
		t.Fatalf("upsert constructs: %v", err)
	}
	constructIDs := make(map[string]int64, len(rows))
	for _, r := range rows {
		constructIDs[r.Code] = r.ID
	}
	// nullable maps a construct code to a nullable ID; a nil code is NULL.
	nullable := func(code *string) pgtype.Int8 {
		if code == nil || *code == "" {
			return pgtype.Int8{}
		}
		id, ok := constructIDs[*code]
		if !ok {
			t.Fatalf("construct %s is not in the registry", *code)
		}
		return pgtype.Int8{Int64: id, Valid: true}
	}

	// Mappings: comparison.json files are read directly. Every mapping is
	// stored, including Empty_Mappings (null target) and null sources.
	mappings := 0
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(catalogueRoot, filepath.FromSlash(path.Dir(e.Path)), catalogue.ComparisonFileName))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var cmp catalogue.Comparison
		if err := json.Unmarshal(raw, &cmp); err != nil {
			t.Fatalf("%s: %v", e.Path, err)
		}
		skill, err := q.GetConceptByCode(ctx, e.Concept.ID)
		if err != nil {
			t.Fatalf("resolve %s: %v", e.Concept.ID, err)
		}
		for srcLang, targets := range cmp {
			for dstLang, list := range targets {
				for _, m := range list {
					s := m.Scores
					_, err := q.CreateSimilarityMapping(ctx, db.CreateSimilarityMappingParams{
						SkillID: skill.ID, SourceLanguage: srcLang, TargetLanguage: dstLang,
						SourceConstructID: nullable(&m.Source), TargetConstructID: nullable(m.Target),
						ScoresPurpose: s.Purpose, ScoresSyntax: s.Syntax, ScoresSemantics: s.Semantics,
						ScoresBehaviour: s.Behaviour, ScoresMemory: s.Memory,
						ScoresTypeSystem: s.TypeSystem, ScoresRuntime: s.Runtime,
						OverallSimilarity: m.Overall,
						Relationship:      db.SimilarityRelationship(m.Relationship),
						LearningAction:    db.LearningAction(m.LearningAction),
					})
					if err != nil {
						t.Fatalf("mapping %s %s->%s (%s->%s): %v", e.Concept.ID, srcLang, dstLang, m.Source, deref(m.Target), err)
					}
					mappings++
				}
			}
		}
	}

	count := func(table string) int {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		return n
	}
	for _, c := range []struct {
		table string
		want  int
	}{
		{"programming_concepts", wantConcepts},
		{"concept_prerequisites", wantPrerequisites},
		{"concept_related_concepts", wantRelated},
		{"concept_learning_objectives", wantObjectives},
		{"tags", wantTags},
		{"constructs", len(constructIDs)},
		{"skill_similarity_mappings", mappings},
	} {
		if got := count(c.table); got != c.want {
			t.Errorf("%s: got %d rows, want %d", c.table, got, c.want)
		}
	}
	if mappings < wantMappings {
		t.Errorf("inserted %d mappings, want at least %d (non-empty ones)", mappings, wantMappings)
	}

	// Spot check: a stored concept reads back in the catalogue shape.
	for _, c := range ordered {
		if len(c.Prerequisites) == 0 || len(c.Tags) == 0 {
			continue
		}
		got, err := repo.GetConcept(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Prerequisites, sortedCopy(c.Prerequisites)) || !slices.Equal(got.Tags, sortedCopy(c.Tags)) {
			t.Errorf("%s: relations differ after round trip: %+v", c.ID, got)
		}
		break
	}
}

func sortedCopy(s []string) []string {
	out := slices.Clone(s)
	sort.Strings(out)
	return out
}

func deref(s *string) string {
	if s == nil {
		return "<null>"
	}
	return *s
}
