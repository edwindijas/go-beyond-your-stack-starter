package services

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

const (
	exUser       = "ex-user"
	exTargetID   = int64(1)
	exSourceID   = int64(2)
	exTargetSlug = "extarget"
	exSourceSlug = "exsource"
)

type exVerifier struct{}

func (exVerifier) VerifyAccessToken(string) (string, error) { return exUser, nil }

// exContext returns a context carrying a user id, built through the real
// Authenticate middleware.
func exContext() context.Context {
	var got context.Context
	h := middleware.Authenticate(exVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	h.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

// Feature: skill-gap-analysis, Property 11: Explanation content
//
// For any concept with a selected candidate (not covered by the own skill),
// the explanation names the source skill, its level, the target skill and the
// similarity as a rounded percentage.
//
// **Validates: Requirements 9.2**
func TestProp_ExplanationContent(t *testing.T) {
	ctx := exContext()
	levels := []repositories.Level{repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced}
	actions := []repositories.LearningAction{
		repositories.ActionIgnore, repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps,
		repositories.ActionReview, repositories.ActionNew,
	}

	rapid.Check(t, func(t *rapid.T) {
		// The source is advanced so the level cap never excludes it.
		srcLevel := repositories.LevelAdvanced
		srcName := rapid.StringMatching(`Src[A-Za-z]{1,6}`).Draw(t, "sourceName")
		tgtName := rapid.StringMatching(`Tgt[A-Za-z]{1,6}`).Draw(t, "targetName")

		n := rapid.IntRange(1, 10).Draw(t, "conceptCount")
		concepts := make([]repositories.ConceptRow, n)
		var mappings []fakerepo.Mapping
		construct := "exsource.construct"
		for i := range concepts {
			concepts[i] = repositories.ConceptRow{
				ID:       int64(i + 1),
				Name:     fmt.Sprintf("concept%d", i),
				Level:    rapid.SampledFrom(levels).Draw(t, "level"),
				Category: "cat",
			}
			mappings = append(mappings, fakerepo.Mapping{
				ConceptID:       concepts[i].ID,
				SourceLanguage:  exSourceSlug,
				TargetLanguage:  exTargetSlug,
				Similarity:      rapid.Float64Range(0, 1).Draw(t, "similarity"),
				Action:          rapid.SampledFrom(actions).Draw(t, "action"),
				TargetConstruct: &construct,
			})
		}

		tslug, sslug := exTargetSlug, exSourceSlug
		repo := &fakerepo.Repo{
			Skills: []fakerepo.Skill{
				{ID: exTargetID, Name: tgtName, LanguageSlug: &tslug},
				{ID: exSourceID, Name: srcName, LanguageSlug: &sslug},
			},
			UserSkills: []fakerepo.UserSkill{{UserID: exUser, SkillID: exSourceID, Level: srcLevel}},
			Concepts:   concepts,
			Mappings:   mappings,
		}

		got, err := New(repo).Analyze(ctx, exTargetID)
		if err != nil {
			t.Fatalf("analyze: %v", err)
		}
		if len(got.Concepts) != n {
			t.Fatalf("expected %d concepts, got %d", n, len(got.Concepts))
		}
		for _, c := range got.Concepts {
			if c.Source == nil || c.Source.Similarity == nil {
				t.Fatalf("concept %d has no selected candidate: %+v", c.ID, c)
			}
			want := []string{
				c.Source.Skill.Name,
				string(c.Source.Skill.Level),
				tgtName,
				fmt.Sprintf("%d%%", int(math.Round(*c.Source.Similarity*100))),
			}
			if c.Source.Skill.Name != srcName || c.Source.Skill.Level != srcLevel {
				t.Fatalf("concept %d: unexpected source %+v", c.ID, c.Source.Skill)
			}
			for _, w := range want {
				if !strings.Contains(c.Explanation, w) {
					t.Fatalf("concept %d (status %s): explanation %q lacks %q", c.ID, c.LearningStatus, c.Explanation, w)
				}
			}
		}
	})
}
