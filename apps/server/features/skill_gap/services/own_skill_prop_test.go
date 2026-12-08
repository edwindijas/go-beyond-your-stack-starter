package services

import (
	"context"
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
	osUser       = "os-user"
	osTargetID   = int64(1)
	osSourceID   = int64(2)
	osTargetSlug = "ostarget"
	osSourceSlug = "ossource"
)

type osVerifier struct{}

func (osVerifier) VerifyAccessToken(string) (string, error) { return osUser, nil }

// osContext returns a context carrying a user id, built through the real
// Authenticate middleware.
func osContext() context.Context {
	var got context.Context
	h := middleware.Authenticate(osVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	h.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

var (
	osLevels  = []repositories.Level{repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced}
	osActions = []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}
)

func osGenLevel() *rapid.Generator[repositories.Level] {
	return rapid.SampledFrom(osLevels)
}

func osDrawConcepts(t *rapid.T) []repositories.ConceptRow {
	n := rapid.IntRange(0, 12).Draw(t, "conceptCount")
	rows := make([]repositories.ConceptRow, n)
	for i := range rows {
		rows[i] = repositories.ConceptRow{
			ID:       int64(i + 1),
			Name:     rapid.StringMatching(`[a-z]{1,6}`).Draw(t, "name"),
			Level:    osGenLevel().Draw(t, "level"),
			Category: rapid.StringMatching(`[a-z]{1,4}`).Draw(t, "category"),
		}
	}
	return rows
}

func osDrawMappings(t *rapid.T, concepts []repositories.ConceptRow) []fakerepo.Mapping {
	{
		var out []fakerepo.Mapping
		for _, c := range concepts {
			n := rapid.IntRange(0, 3).Draw(t, "mappings")
			for i := 0; i < n; i++ {
				tc := "ostarget.construct"
				var target *string
				if rapid.Bool().Draw(t, "hasTarget") {
					target = &tc
				}
				out = append(out, fakerepo.Mapping{
					ConceptID:       c.ID,
					SourceLanguage:  osSourceSlug,
					TargetLanguage:  osTargetSlug,
					Similarity:      float64(rapid.IntRange(0, 100).Draw(t, "similarity")) / 100,
					Action:          rapid.SampledFrom(osActions).Draw(t, "action"),
					TargetConstruct: target,
				})
			}
		}
		return out
	}
}

// osRepo builds a repository. ownLevel nil means the user lacks the target skill.
func osRepo(concepts []repositories.ConceptRow, mappings []fakerepo.Mapping, srcLevel *repositories.Level, ownLevel *repositories.Level) *fakerepo.Repo {
	tslug, sslug := osTargetSlug, osSourceSlug
	r := &fakerepo.Repo{
		Skills: []fakerepo.Skill{
			{ID: osTargetID, Name: "OsTarget", LanguageSlug: &tslug},
			{ID: osSourceID, Name: "OsSource", LanguageSlug: &sslug},
		},
		Concepts: concepts,
		Mappings: mappings,
	}
	if srcLevel != nil {
		r.UserSkills = append(r.UserSkills, fakerepo.UserSkill{UserID: osUser, SkillID: osSourceID, Level: *srcLevel})
	}
	if ownLevel != nil {
		r.UserSkills = append(r.UserSkills, fakerepo.UserSkill{UserID: osUser, SkillID: osTargetID, Level: *ownLevel})
	}
	return r
}

// Feature: skill-gap-analysis, Property 5: Own target skill takes precedence
//
// **Validates: Requirements 7.1, 7.2**
func TestProp_OwnSkillPrecedence(t *testing.T) {
	ctx := osContext()
	rapid.Check(t, func(t *rapid.T) {
		concepts := osDrawConcepts(t)
		mappings := osDrawMappings(t, concepts)
		ownLevel := osGenLevel().Draw(t, "ownLevel")
		var srcLevel *repositories.Level
		if rapid.Bool().Draw(t, "hasSource") {
			l := osGenLevel().Draw(t, "srcLevel")
			srcLevel = &l
		}

		with, err := New(osRepo(concepts, mappings, srcLevel, &ownLevel)).Analyze(ctx, osTargetID)
		if err != nil {
			t.Fatalf("analyze with own skill: %v", err)
		}
		without, err := New(osRepo(concepts, mappings, srcLevel, nil)).Analyze(ctx, osTargetID)
		if err != nil {
			t.Fatalf("analyze without own skill: %v", err)
		}
		if len(with.Concepts) != len(concepts) || len(without.Concepts) != len(concepts) {
			t.Fatalf("expected %d concepts, got %d and %d", len(concepts), len(with.Concepts), len(without.Concepts))
		}

		baseline := make(map[int64]ConceptResult, len(without.Concepts))
		for _, c := range without.Concepts {
			baseline[c.ID] = c
		}
		for _, c := range with.Concepts {
			if c.Level.Rank() <= ownLevel.Rank() {
				if c.LearningStatus != repositories.StatusIgnore {
					t.Fatalf("concept %d (%s) at or below own level %s: status %s", c.ID, c.Level, ownLevel, c.LearningStatus)
				}
				if c.Source == nil || c.Source.Skill.ID != osTargetID || c.Source.Skill.Level != ownLevel {
					t.Fatalf("concept %d: source is not the own skill: %+v", c.ID, c.Source)
				}
				continue
			}
			if want := baseline[c.ID]; !reflect.DeepEqual(c, want) {
				t.Fatalf("concept %d above own level differs from no-own-skill result:\n got %+v\nwant %+v", c.ID, c, want)
			}
		}
	})
}
