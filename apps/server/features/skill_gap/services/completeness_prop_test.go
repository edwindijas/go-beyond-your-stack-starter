package services

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var (
	cpLevels  = []repositories.Level{repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced}
	cpActions = []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}
	cpLangs = []string{"go", "java", "python", "javascript"}
)

const (
	cpTargetSlug = "rust"
	cpUserID     = "user-1"
)

// cpConcepts draws concepts with unique ids and parent ids that are nil or
// refer to another generated concept.
func cpConcepts(t *rapid.T) []repositories.ConceptRow {
	n := rapid.IntRange(0, 25).Draw(t, "concepts")
	rows := make([]repositories.ConceptRow, n)
	for i := range rows {
		id := int64(i + 1)
		var parent *int64
		if n > 1 && rapid.Bool().Draw(t, "hasParent") {
			p := int64(rapid.IntRange(1, n).Draw(t, "parent"))
			parent = &p
		}
		rows[i] = repositories.ConceptRow{
			ID:          id,
			Name:        rapid.StringMatching(`[a-z]{1,6}`).Draw(t, "name"),
			Description: rapid.String().Draw(t, "description"),
			Level:       rapid.SampledFrom(cpLevels).Draw(t, "level"),
			Category:    rapid.StringMatching(`[a-z]{1,4}`).Draw(t, "category"),
			ParentID:    parent,
		}
	}
	return rows
}

// cpMappings draws mapping rows, a share of which have no target construct.
func cpMappings(t *rapid.T, concepts []repositories.ConceptRow) []fakerepo.Mapping {
	if len(concepts) == 0 {
		return nil
	}
	n := rapid.IntRange(0, 60).Draw(t, "mappings")
	out := make([]fakerepo.Mapping, n)
	for i := range out {
		m := fakerepo.Mapping{
			ConceptID:      rapid.SampledFrom(concepts).Draw(t, "mappingConcept").ID,
			SourceLanguage: rapid.SampledFrom(cpLangs).Draw(t, "sourceLanguage"),
			TargetLanguage: cpTargetSlug,
			Similarity:     rapid.Float64Range(0, 1).Draw(t, "similarity"),
			Action:         rapid.SampledFrom(cpActions).Draw(t, "action"),
		}
		if rapid.Bool().Draw(t, "hasTarget") {
			code := "rust.construct"
			m.TargetConstruct = &code
		}
		out[i] = m
	}
	return out
}

// Feature: skill-gap-analysis, Property 6: Completeness and hierarchy preservation.
//
// **Validates: Requirements 8.1, 8.2, 8.4**
func TestAnalyze_CompletenessProperty(t *testing.T) {
	ctx := authedContext(t)
	rapid.Check(t, func(rt *rapid.T) {
		concepts := cpConcepts(rt)
		mappings := cpMappings(rt, concepts)

		slug := func(s string) *string { return &s }
		skills := []fakerepo.Skill{{ID: 1, Name: "Rust", LanguageSlug: slug(cpTargetSlug)}}
		var userSkills []fakerepo.UserSkill
		for i, lang := range cpLangs {
			id := int64(i + 2)
			skills = append(skills, fakerepo.Skill{ID: id, Name: lang, LanguageSlug: slug(lang)})
			if rapid.Bool().Draw(rt, "userKnows") {
				userSkills = append(userSkills, fakerepo.UserSkill{
					UserID: cpUserID, SkillID: id, Level: rapid.SampledFrom(cpLevels).Draw(rt, "userLevel"),
				})
			}
		}
		if rapid.Bool().Draw(rt, "userKnowsTarget") {
			userSkills = append(userSkills, fakerepo.UserSkill{
				UserID: cpUserID, SkillID: 1, Level: rapid.SampledFrom(cpLevels).Draw(rt, "ownLevel"),
			})
		}

		repo := &fakerepo.Repo{Skills: skills, UserSkills: userSkills, Concepts: concepts, Mappings: mappings}
		got, err := New(repo).Analyze(ctx, 1)
		if err != nil {
			rt.Fatalf("Analyze: %v", err)
		}

		if len(got.Concepts) != len(concepts) {
			rt.Fatalf("got %d concepts, want %d", len(got.Concepts), len(concepts))
		}
		seen := make(map[int64]ConceptResult, len(got.Concepts))
		for _, c := range got.Concepts {
			if _, dup := seen[c.ID]; dup {
				rt.Fatalf("concept %d appears more than once", c.ID)
			}
			seen[c.ID] = c
		}
		for _, in := range concepts {
			out, ok := seen[in.ID]
			if !ok {
				rt.Fatalf("concept %d is missing", in.ID)
			}
			switch {
			case in.ParentID == nil && out.ParentID != nil:
				rt.Fatalf("concept %d: parent_id %d, want nil", in.ID, *out.ParentID)
			case in.ParentID != nil && (out.ParentID == nil || *out.ParentID != *in.ParentID):
				rt.Fatalf("concept %d: parent_id changed from %d", in.ID, *in.ParentID)
			}
		}
	})
}

// A concept whose only mapping rows have no target construct has no candidate,
// so it is new (Requirement 8.4).
func TestAnalyze_OnlyConstructlessRowsIsNew(t *testing.T) {
	slug := "rust"
	src := "go"
	repo := &fakerepo.Repo{
		Skills: []fakerepo.Skill{
			{ID: 1, Name: "Rust", LanguageSlug: &slug},
			{ID: 2, Name: "Go", LanguageSlug: &src},
		},
		UserSkills: []fakerepo.UserSkill{{UserID: cpUserID, SkillID: 2, Level: repositories.LevelAdvanced}},
		Concepts:   []repositories.ConceptRow{{ID: 1, Name: "a", Level: repositories.LevelBasic, Category: "c"}},
		Mappings: []fakerepo.Mapping{
			{ConceptID: 1, SourceLanguage: "go", TargetLanguage: "rust", Similarity: 1, Action: repositories.ActionIgnore},
		},
	}
	got, err := New(repo).Analyze(authedContext(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Concepts) != 1 || got.Concepts[0].LearningStatus != repositories.StatusNew {
		t.Fatalf("got %+v", got.Concepts)
	}
}
