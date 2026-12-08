package services

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var (
	hiLanguages = []string{"go", "python", "java", "rust"}
	hiLevels    = []repositories.Level{basic, mid, adv}
	hiActions   = []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}
)

// hiParents draws a parent assignment for n concepts: each parent is nil or
// the id of another concept.
func hiParents(t *rapid.T, ids []int64, label string) []*int64 {
	out := make([]*int64, len(ids))
	for i := range ids {
		if rapid.Bool().Draw(t, fmt.Sprintf("%s-has-parent-%d", label, i)) && len(ids) > 1 {
			j := rapid.IntRange(0, len(ids)-1).Draw(t, fmt.Sprintf("%s-parent-%d", label, i))
			if j == i {
				j = (j + 1) % len(ids)
			}
			p := ids[j]
			out[i] = &p
		}
	}
	return out
}

// hiStatuses runs the service and returns the status of each concept by id.
func hiStatuses(t *rapid.T, base *fakerepo.Repo, concepts []repositories.ConceptRow, parents []*int64, target int64, t0 *testing.T) map[int64]repositories.Status {
	repo := *base
	repo.Concepts = make([]repositories.ConceptRow, len(concepts))
	for i, c := range concepts {
		c.ParentID = parents[i]
		repo.Concepts[i] = c
	}
	got, err := New(&repo).Analyze(authedContext(t0), target)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	out := make(map[int64]repositories.Status, len(got.Concepts))
	for _, c := range got.Concepts {
		out[c.ID] = c.LearningStatus
	}
	return out
}

// Feature: skill-gap-analysis, Property 7: Hierarchy independence.
//
// **Validates: Requirements 8.3**
func TestHierarchyIndependenceProperty(t *testing.T) {
	t0 := t
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 8).Draw(t, "concepts")
		concepts := make([]repositories.ConceptRow, n)
		ids := make([]int64, n)
		for i := range concepts {
			ids[i] = int64(100 + i)
			concepts[i] = repositories.ConceptRow{
				ID:          ids[i],
				Name:        fmt.Sprintf("concept-%d", i),
				Description: "d",
				Level:       rapid.SampledFrom(hiLevels).Draw(t, fmt.Sprintf("level-%d", i)),
				Category:    "core",
			}
		}

		// Skills: one per language; the last one is the target.
		var skills []fakerepo.Skill
		for i, lang := range hiLanguages {
			skills = append(skills, fakerepo.Skill{ID: int64(i + 1), Name: lang, LanguageSlug: strp(lang)})
		}
		targetIdx := rapid.IntRange(0, len(hiLanguages)-1).Draw(t, "target")
		target := skills[targetIdx]

		var userSkills []fakerepo.UserSkill
		for _, s := range skills {
			if rapid.Bool().Draw(t, "knows-"+*s.LanguageSlug) {
				userSkills = append(userSkills, fakerepo.UserSkill{
					UserID: "user-1", SkillID: s.ID,
					Level: rapid.SampledFrom(hiLevels).Draw(t, "skill-level-"+*s.LanguageSlug),
				})
			}
		}

		var mappings []fakerepo.Mapping
		for _, id := range ids {
			for k := rapid.IntRange(0, 4).Draw(t, "mappings"); k > 0; k-- {
				m := fakerepo.Mapping{
					ConceptID:      id,
					SourceLanguage: rapid.SampledFrom(hiLanguages).Draw(t, "src"),
					TargetLanguage: *target.LanguageSlug,
					Similarity:     float64(rapid.IntRange(0, 100).Draw(t, "sim")) / 100,
					Action:         rapid.SampledFrom(hiActions).Draw(t, "action"),
				}
				if rapid.Bool().Draw(t, "has-target-construct") {
					m.TargetConstruct = strp("construct")
				}
				mappings = append(mappings, m)
			}
		}

		base := &fakerepo.Repo{Skills: skills, UserSkills: userSkills, Mappings: mappings}

		first := hiStatuses(t, base, concepts, hiParents(t, ids, "a"), target.ID, t0)
		second := hiStatuses(t, base, concepts, hiParents(t, ids, "b"), target.ID, t0)

		if len(first) != n || len(second) != n {
			t.Fatalf("expected %d concepts, got %d and %d", n, len(first), len(second))
		}
		for id, st := range first {
			if second[id] != st {
				t.Fatalf("concept %d: status %q with parents A, %q with parents B", id, st, second[id])
			}
		}
	}) // rapid runs 100 iterations by default
}
