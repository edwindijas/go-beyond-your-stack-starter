package services

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var roLevels = []repositories.Level{
	repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced,
}

// roConcepts draws concepts with unique ids and small category and name
// alphabets, so ties on level and category are common.
func roConcepts(t *rapid.T) []repositories.ConceptRow {
	n := rapid.IntRange(0, 30).Draw(t, "concepts")
	rows := make([]repositories.ConceptRow, n)
	for i := range rows {
		rows[i] = repositories.ConceptRow{
			ID:       int64(i + 1),
			Name:     rapid.StringMatching(`[a-c]{1,3}`).Draw(t, "name"),
			Level:    rapid.SampledFrom(roLevels).Draw(t, "level"),
			Category: rapid.StringMatching(`[a-c]{1,2}`).Draw(t, "category"),
		}
	}
	return rows
}

// Feature: skill-gap-analysis, Property 10: Result ordering.
//
// **Validates: Requirements 10.10**
func TestAnalyze_ResultOrderingProperty(t *testing.T) {
	ctx := authedContext(t)
	rapid.Check(t, func(rt *rapid.T) {
		concepts := roConcepts(rt)
		slug := "rust"
		repo := &fakerepo.Repo{
			Skills:   []fakerepo.Skill{{ID: 1, Name: "Rust", LanguageSlug: &slug}},
			Concepts: concepts,
		}
		got, err := New(repo).Analyze(ctx, 1)
		if err != nil {
			rt.Fatalf("Analyze: %v", err)
		}
		if len(got.Concepts) != len(concepts) {
			rt.Fatalf("got %d concepts, want %d", len(got.Concepts), len(concepts))
		}
		for i := 1; i < len(got.Concepts); i++ {
			a, b := got.Concepts[i-1], got.Concepts[i]
			switch {
			case a.Level.Rank() != b.Level.Rank():
				if a.Level.Rank() > b.Level.Rank() {
					rt.Fatalf("position %d: level %s before %s", i, a.Level, b.Level)
				}
			case a.Category != b.Category:
				if a.Category > b.Category {
					rt.Fatalf("position %d: category %q before %q", i, a.Category, b.Category)
				}
			case a.Name > b.Name:
				rt.Fatalf("position %d: name %q before %q", i, a.Name, b.Name)
			}
		}
	})
}
