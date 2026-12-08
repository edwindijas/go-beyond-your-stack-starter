package repositories_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var (
	propLanguages = []string{"go", "python", "java", "rust"}
	propLevels    = []repositories.Level{repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced}
	propActions   = []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}
	propCategories = []string{"core", "types", "flow"}
	propNames      = []string{"alpha", "beta", "gamma"}
	propSupported  = []string{"*", "go", "python", "java"}
)

const constructsPerLanguage = 3

type genConcept struct {
	Name     string
	Category string
	Level    repositories.Level
	// Supported is the concept's supported list.
	Supported []string
	// Parent is the index of an earlier concept, or -1.
	Parent int
}

type genMapping struct {
	Concept         int
	Source, Target  string
	SourceConstruct int // -1 for none
	TargetConstruct int // -1 for none
	SimilarityQ     int // similarity = SimilarityQ / 4
	Action          repositories.LearningAction
}

func (m genMapping) key() [5]any {
	return [5]any{m.Concept, m.Source, m.Target, m.SourceConstruct, m.TargetConstruct}
}

func genConcepts() *rapid.Generator[[]genConcept] {
	return rapid.Custom(func(t *rapid.T) []genConcept {
		n := rapid.IntRange(0, 6).Draw(t, "concepts")
		out := make([]genConcept, n)
		for i := range out {
			out[i] = genConcept{
				Name:      rapid.SampledFrom(propNames).Draw(t, "name"),
				Category:  rapid.SampledFrom(propCategories).Draw(t, "category"),
				Level:     rapid.SampledFrom(propLevels).Draw(t, "level"),
				Parent:    -1,
				Supported: rapid.SliceOfNDistinct(rapid.SampledFrom(propSupported), 1, 3, func(s string) string { return s }).Draw(t, "supported"),
			}
			if i > 0 && rapid.Bool().Draw(t, "hasParent") {
				out[i].Parent = rapid.IntRange(0, i-1).Draw(t, "parent")
			}
		}
		return out
	})
}

func genMappings(concepts int) *rapid.Generator[[]genMapping] {
	if concepts == 0 {
		return rapid.Just([]genMapping(nil))
	}
	one := rapid.Custom(func(t *rapid.T) genMapping {
		src := rapid.SampledFrom(propLanguages).Draw(t, "source")
		tgt := rapid.SampledFrom(propLanguages).Filter(func(l string) bool { return l != src }).Draw(t, "target")
		return genMapping{
			Concept:         rapid.IntRange(0, concepts-1).Draw(t, "concept"),
			Source:          src,
			Target:          tgt,
			SourceConstruct: rapid.IntRange(-1, constructsPerLanguage-1).Draw(t, "sourceConstruct"),
			TargetConstruct: rapid.IntRange(-1, constructsPerLanguage-1).Draw(t, "targetConstruct"),
			SimilarityQ:     rapid.IntRange(0, 4).Draw(t, "similarity"),
			Action:          rapid.SampledFrom(propActions).Draw(t, "action"),
		}
	})
	return rapid.SliceOfN(one, 0, 30)
}

func genSources(target string) *rapid.Generator[[]repositories.SourceLanguage] {
	return rapid.Custom(func(t *rapid.T) []repositories.SourceLanguage {
		var out []repositories.SourceLanguage
		next := int64(1)
		for _, lang := range propLanguages {
			if lang == target || !rapid.Bool().Draw(t, "knows "+lang) {
				continue
			}
			// Skill ids are distinct per language; the order is shuffled by the draw.
			id := next + int64(rapid.IntRange(0, 50).Draw(t, "skillIDOffset"))*10
			next++
			out = append(out, repositories.SourceLanguage{
				Slug:      lang,
				Level:     rapid.SampledFrom(propLevels).Draw(t, "sourceLevel"),
				SkillID:   id,
				SkillName: lang,
			})
		}
		return out
	})
}

// TestProperty_ListConceptCandidatesMatchesReference checks Property 3:
// candidate selection matches the reference.
//
// **Validates: Requirements 4.1, 4.2, 4.3, 4.4, 5.1, 5.2, 5.3, 5.5, 15.4**
func TestProperty_ListConceptCandidatesMatchesReference(t *testing.T) {
	pool := testdb.New(t) // skips without TEST_DATABASE_URL
	ctx := context.Background()

	rapid.Check(t, func(rt *rapid.T) {
		concepts := genConcepts().Draw(rt, "concepts")
		mappings := genMappings(len(concepts)).Draw(rt, "mappings")
		target := rapid.SampledFrom(propLanguages).Draw(rt, "targetLanguage")
		sources := genSources(target).Draw(rt, "sources")

		tx, err := pool.Begin(ctx)
		if err != nil {
			rt.Fatalf("begin: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()

		ids := make([]int64, len(concepts))
		refConcepts := make([]repositories.ConceptRow, len(concepts))
		for i, c := range concepts {
			var parent *int64
			if c.Parent >= 0 {
				parent = &ids[c.Parent]
			}
			slug := fmt.Sprintf("c%d", i)
			err := tx.QueryRow(ctx, `INSERT INTO programming_concepts (code, name, slug, description, level, category, parent_id, supported, learning_order)
				VALUES ('prog.' || $1::text || '.' || $2::text, $3, $2, 'desc', $1::concept_level, $4, $5, $6, $7) RETURNING id`,
				string(c.Level), slug, c.Name, c.Category, parent, c.Supported, i+1).Scan(&ids[i])
			if err != nil {
				rt.Fatalf("insert concept: %v", err)
			}
			refConcepts[i] = repositories.ConceptRow{
				ID: ids[i], Name: c.Name, Description: "desc", Level: c.Level, Category: c.Category, ParentID: parent,
				Catalogue: "programming", Supported: c.Supported, LearningOrder: i + 1,
			}
		}

		constructIDs := map[string]int64{}
		constructCode := func(lang string, j int) string { return fmt.Sprintf("%s.k%d", lang, j) }
		for _, lang := range propLanguages {
			for j := 0; j < constructsPerLanguage; j++ {
				code := constructCode(lang, j)
				var id int64
				if err := tx.QueryRow(ctx, `INSERT INTO constructs (code, language, name, description)
					VALUES ($1, $2, 'n', 'd') RETURNING id`, code, lang).Scan(&id); err != nil {
					rt.Fatalf("insert construct: %v", err)
				}
				constructIDs[code] = id
			}
		}

		seen := map[[5]any]bool{}
		var refMappings []fakerepo.Mapping
		for _, m := range mappings {
			if seen[m.key()] {
				continue // the table has a unique index over these columns
			}
			seen[m.key()] = true
			rel := "similar"
			var srcID, tgtID *int64
			var srcCode, tgtCode *string
			if m.SourceConstruct >= 0 {
				code := constructCode(m.Source, m.SourceConstruct)
				id := constructIDs[code]
				srcID, srcCode = &id, &code
			}
			if m.TargetConstruct >= 0 {
				code := constructCode(m.Target, m.TargetConstruct)
				id := constructIDs[code]
				tgtID, tgtCode = &id, &code
			} else {
				rel = "none" // the schema requires no target construct iff relationship is none
			}
			sim := float64(m.SimilarityQ) / 4
			_, err := tx.Exec(ctx, `INSERT INTO skill_similarity_mappings
				(skill_id, scores_purpose, scores_syntax, scores_semantics, scores_behaviour, scores_memory, scores_type_system, scores_runtime,
				 overall_similarity, relationship, learning_action, source_language, target_language, source_construct_id, target_construct_id)
				VALUES ($1, .5, .5, .5, .5, .5, .5, .5, $2, $3::similarity_relationship, $4::learning_action, $5, $6, $7, $8)`,
				ids[m.Concept], sim, rel, string(m.Action), m.Source, m.Target, srcID, tgtID)
			if err != nil {
				rt.Fatalf("insert mapping: %v", err)
			}
			refMappings = append(refMappings, fakerepo.Mapping{
				ConceptID: ids[m.Concept], SourceLanguage: m.Source, TargetLanguage: m.Target,
				Similarity: sim, Action: m.Action, SourceConstruct: srcCode, TargetConstruct: tgtCode,
			})
		}

		in := repositories.CandidateInput{
			TargetLanguage:  target,
			Sources:         sources,
			IncludeAll:      rapid.Bool().Draw(rt, "includeAll"),
			ApplicableSlugs: rapid.SliceOfNDistinct(rapid.SampledFrom(propSupported), 0, 4, func(s string) string { return s }).Draw(rt, "applicable"),
		}
		got, err := repositories.New(txConn{tx}).ListConceptCandidates(ctx, in)
		if err != nil {
			rt.Fatalf("ListConceptCandidates: %v", err)
		}
		want := fakerepo.SelectCandidates(refConcepts, refMappings, in)
		if !reflect.DeepEqual(got, want) {
			rt.Fatalf("repository and reference differ\ninput: %+v\ngot:  %s\nwant: %s", in, describe(got), describe(want))
		}
	})
}

// txConn adapts a pgx.Tx to the sqlc DBTX interface.
type txConn struct{ pgx.Tx }

func describe(rows []repositories.ConceptRow) string {
	s := ""
	for _, r := range rows {
		s += fmt.Sprintf("\n  {id:%d %s/%s/%s", r.ID, r.Level, r.Category, r.Name)
		if r.Candidate != nil {
			c := *r.Candidate
			sc := "<nil>"
			if c.SourceConstruct != nil {
				sc = *c.SourceConstruct
			}
			s += fmt.Sprintf(" cand:{skill:%d lvl:%s sim:%v act:%s src:%s tgt:%s}", c.SourceSkillID, c.SourceLevel, c.Similarity, c.Action, sc, c.TargetConstruct)
		}
		s += "}"
	}
	return s
}
