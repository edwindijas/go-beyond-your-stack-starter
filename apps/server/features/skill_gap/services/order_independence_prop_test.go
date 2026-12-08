package services

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

const (
	oiUser       = "oi-user"
	oiTargetID   = int64(100)
	oiTargetSlug = "oitarget"
)

type oiVerifier struct{}

func (oiVerifier) VerifyAccessToken(string) (string, error) { return oiUser, nil }

// oiContext returns a context carrying a user id, built through the real
// Authenticate middleware.
func oiContext() context.Context {
	var got context.Context
	h := middleware.Authenticate(oiVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	h.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

var (
	oiLevels  = []repositories.Level{repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced}
	oiActions = []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}
)

// oiScenario is a generated skill tree, user skills, concepts and mappings.
type oiScenario struct {
	skills     []fakerepo.Skill
	userSkills []fakerepo.UserSkill
	concepts   []repositories.ConceptRow
	mappings   []fakerepo.Mapping
}

func (s oiScenario) repo(userSkills []fakerepo.UserSkill) *fakerepo.Repo {
	return &fakerepo.Repo{
		Skills:     s.skills,
		UserSkills: userSkills,
		Concepts:   s.concepts,
		Mappings:   s.mappings,
	}
}

func oiDrawScenario(t *rapid.T) oiScenario {
	var s oiScenario

	tslug := oiTargetSlug
	s.skills = append(s.skills, fakerepo.Skill{ID: oiTargetID, Name: "OiTarget", LanguageSlug: &tslug})

	// Source skills form a forest: each may have a parent among earlier skills.
	// A skill may lack a slug, so ancestors can carry or lack a language.
	n := rapid.IntRange(1, 6).Draw(t, "skillCount")
	slugs := []string{}
	for i := 1; i <= n; i++ {
		sk := fakerepo.Skill{ID: int64(i), Name: fmt.Sprintf("OiSkill%d", i)}
		if i > 1 && rapid.Bool().Draw(t, "hasParent") {
			p := int64(rapid.IntRange(1, i-1).Draw(t, "parent"))
			sk.ParentID = &p
		}
		if rapid.IntRange(0, 4).Draw(t, "slugChoice") > 0 {
			slug := fmt.Sprintf("oilang%d", i)
			sk.LanguageSlug = &slug
			slugs = append(slugs, slug)
		}
		s.skills = append(s.skills, sk)
	}

	// Each skill (including the target) may be a user skill. Draw at least one value.
	for _, sk := range s.skills {
		if rapid.Bool().Draw(t, "owned") {
			s.userSkills = append(s.userSkills, fakerepo.UserSkill{
				UserID:  oiUser,
				SkillID: sk.ID,
				Level:   rapid.SampledFrom(oiLevels).Draw(t, "level"),
			})
		}
	}

	conceptCount := rapid.IntRange(0, 10).Draw(t, "conceptCount")
	for i := 0; i < conceptCount; i++ {
		s.concepts = append(s.concepts, repositories.ConceptRow{
			ID:       int64(i + 1),
			Name:     rapid.StringMatching(`[a-z]{1,4}`).Draw(t, "name"),
			Level:    rapid.SampledFrom(oiLevels).Draw(t, "conceptLevel"),
			Category: rapid.StringMatching(`[a-z]{1,3}`).Draw(t, "category"),
		})
	}

	if len(slugs) > 0 {
		for _, c := range s.concepts {
			m := rapid.IntRange(0, 4).Draw(t, "mappingCount")
			for j := 0; j < m; j++ {
				var target *string
				if rapid.Bool().Draw(t, "hasTarget") {
					tc := "oitarget.construct"
					target = &tc
				}
				s.mappings = append(s.mappings, fakerepo.Mapping{
					ConceptID:       c.ID,
					SourceLanguage:  rapid.SampledFrom(slugs).Draw(t, "sourceLanguage"),
					TargetLanguage:  oiTargetSlug,
					Similarity:      float64(rapid.IntRange(0, 100).Draw(t, "similarity")) / 100,
					Action:          rapid.SampledFrom(oiActions).Draw(t, "action"),
					TargetConstruct: target,
				})
			}
		}
	}
	return s
}

// oiShuffle returns a copy of in in a permutation drawn by rapid (Fisher-Yates).
func oiShuffle(t *rapid.T, in []fakerepo.UserSkill) []fakerepo.UserSkill {
	out := append([]fakerepo.UserSkill(nil), in...)
	for i := len(out) - 1; i > 0; i-- {
		j := rapid.IntRange(0, i).Draw(t, "swap")
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Feature: skill-gap-analysis, Property 9: Order independence
//
// **Validates: Requirements 5.4**
func TestProp_OrderIndependence(t *testing.T) {
	ctx := oiContext()
	rapid.Check(t, func(t *rapid.T) {
		s := oiDrawScenario(t)

		want, err := New(s.repo(s.userSkills)).Analyze(ctx, oiTargetID)
		if err != nil {
			t.Fatalf("analyze original order: %v", err)
		}
		shuffled := oiShuffle(t, s.userSkills)
		got, err := New(s.repo(shuffled)).Analyze(ctx, oiTargetID)
		if err != nil {
			t.Fatalf("analyze shuffled order: %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("analysis depends on user skill order\n original %v\n shuffled %v\n got  %+v\n want %+v",
				s.userSkills, shuffled, got, want)
		}
	})
}
