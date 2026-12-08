package services

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var (
	ccLevels = []repositories.Level{
		repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced,
	}
	ccActions = []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}
	ccLangs = []string{"go", "java", "python"}
)

const (
	ccTargetSlug = "rust"
	ccUserID     = "user-1"
)

// ccTally counts concepts per status and per level from the listed concepts.
func ccTally(concepts []ConceptResult) (Counts, map[repositories.Level]*Counts) {
	var total Counts
	byLevel := map[repositories.Level]*Counts{}
	for _, l := range ccLevels {
		byLevel[l] = &Counts{}
	}
	for _, c := range concepts {
		ccAdd(&total, c.LearningStatus)
		ccAdd(byLevel[c.Level], c.LearningStatus)
	}
	return total, byLevel
}

func ccAdd(c *Counts, st repositories.Status) {
	c.Total++
	switch st {
	case repositories.StatusIgnore:
		c.Ignore++
	case repositories.StatusAdaptAndFillGaps:
		c.AdaptAndFillGaps++
	case repositories.StatusNew:
		c.New++
	}
}

// ccStatusSum is the sum of the three status counts.
func ccStatusSum(c Counts) int { return c.New + c.AdaptAndFillGaps + c.Ignore }

// Feature: skill-gap-analysis, Property 8: Count consistency.
//
// **Validates: Requirements 10.2, 10.3, 10.8, 10.9**
func TestAnalyze_CountConsistencyProperty(t *testing.T) {
	ctx := authedContext(t)
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(0, 30).Draw(rt, "concepts")
		concepts := make([]repositories.ConceptRow, n)
		for i := range concepts {
			concepts[i] = repositories.ConceptRow{
				ID:       int64(i + 1),
				Name:     rapid.StringMatching(`[a-z]{1,6}`).Draw(rt, "name"),
				Level:    rapid.SampledFrom(ccLevels).Draw(rt, "level"),
				Category: rapid.StringMatching(`[a-z]{1,4}`).Draw(rt, "category"),
			}
		}

		var mappings []fakerepo.Mapping
		if n > 0 {
			count := rapid.IntRange(0, 80).Draw(rt, "mappings")
			for i := 0; i < count; i++ {
				m := fakerepo.Mapping{
					ConceptID:      int64(rapid.IntRange(1, n).Draw(rt, "mappingConcept")),
					SourceLanguage: rapid.SampledFrom(ccLangs).Draw(rt, "sourceLanguage"),
					TargetLanguage: ccTargetSlug,
					Similarity:     rapid.Float64Range(0, 1).Draw(rt, "similarity"),
					Action:         rapid.SampledFrom(ccActions).Draw(rt, "action"),
				}
				if rapid.Bool().Draw(rt, "hasTarget") {
					code := "rust.construct"
					m.TargetConstruct = &code
				}
				mappings = append(mappings, m)
			}
		}

		slug := func(s string) *string { return &s }
		skills := []fakerepo.Skill{{ID: 1, Name: "Rust", LanguageSlug: slug(ccTargetSlug)}}
		var userSkills []fakerepo.UserSkill
		for i, lang := range ccLangs {
			id := int64(i + 2)
			skills = append(skills, fakerepo.Skill{ID: id, Name: lang, LanguageSlug: slug(lang)})
			if rapid.Bool().Draw(rt, "userKnows") {
				userSkills = append(userSkills, fakerepo.UserSkill{
					UserID: ccUserID, SkillID: id, Level: rapid.SampledFrom(ccLevels).Draw(rt, "userLevel"),
				})
			}
		}
		if rapid.Bool().Draw(rt, "userKnowsTarget") {
			userSkills = append(userSkills, fakerepo.UserSkill{
				UserID: ccUserID, SkillID: 1, Level: rapid.SampledFrom(ccLevels).Draw(rt, "ownLevel"),
			})
		}

		repo := &fakerepo.Repo{Skills: skills, UserSkills: userSkills, Concepts: concepts, Mappings: mappings}
		got, err := New(repo).Analyze(ctx, 1)
		if err != nil {
			rt.Fatalf("Analyze: %v", err)
		}

		// Listed concepts equal the summary total.
		if len(got.Concepts) != got.Summary.Total {
			rt.Fatalf("listed %d concepts, summary total %d", len(got.Concepts), got.Summary.Total)
		}

		// Summary and level counts equal the tallies.
		wantTotal, wantLevels := ccTally(got.Concepts)
		if got.Summary != wantTotal {
			rt.Fatalf("summary %+v, tally %+v", got.Summary, wantTotal)
		}
		gotLevels := map[repositories.Level]Counts{
			repositories.LevelBasic:        got.Levels.Basic,
			repositories.LevelIntermediate: got.Levels.Intermediate,
			repositories.LevelAdvanced:     got.Levels.Advanced,
		}
		levelTotals := 0
		for _, l := range ccLevels {
			if gotLevels[l] != *wantLevels[l] {
				rt.Fatalf("level %s: got %+v, tally %+v", l, gotLevels[l], *wantLevels[l])
			}
			if ccStatusSum(gotLevels[l]) != gotLevels[l].Total {
				rt.Fatalf("level %s: status counts %d, total %d", l, ccStatusSum(gotLevels[l]), gotLevels[l].Total)
			}
			levelTotals += gotLevels[l].Total
		}

		// Level totals add up to the summary total, as do the status counts.
		if levelTotals != got.Summary.Total {
			rt.Fatalf("level totals %d, summary total %d", levelTotals, got.Summary.Total)
		}
		if ccStatusSum(got.Summary) != got.Summary.Total {
			rt.Fatalf("summary status counts %d, total %d", ccStatusSum(got.Summary), got.Summary.Total)
		}
	})
}
