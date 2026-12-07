package services_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

const uniqUser = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"

type uniqVerifier struct{}

func (uniqVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// uniqCtx returns a context carrying userID, built through the real
// Authenticate middleware.
func uniqCtx(t *rapid.T, userID string) context.Context {
	t.Helper()
	var got context.Context
	h := middleware.Authenticate(uniqVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+userID)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("authenticate did not call next")
	}
	return got
}

// Feature: profile-and-skills-management, Property 5: One entry per user and skill
//
// **Validates: Requirements 5.6**
func TestPropUniqOneEntryPerUserAndSkill(t *testing.T) {
	levels := []string{"", "basic", "intermediate", "advanced"}
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		for id := int64(1); id <= 5; id++ {
			repo.RegisterSkill(id, "skill")
		}
		svc := services.New(repo)
		ctx := uniqCtx(t, uniqUser)

		skill := rapid.Int64Range(1, 5).Draw(t, "skill")
		level1 := rapid.SampledFrom(levels).Draw(t, "level1")
		level2 := rapid.SampledFrom(levels).Draw(t, "level2")

		if _, err := svc.Add(ctx, services.AddInput{SkillID: skill, SkillLevel: level1}); err != nil {
			t.Fatalf("first Add: %v", err)
		}
		if _, err := svc.Add(ctx, services.AddInput{SkillID: skill, SkillLevel: level2}); !errors.Is(err, services.ErrDuplicate) {
			t.Fatalf("second Add error = %v, want ErrDuplicate", err)
		}

		list, err := svc.List(ctx)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		n := 0
		for _, us := range list {
			if us.Skill.ID == skill {
				n++
			}
		}
		if n != 1 || len(list) != 1 {
			t.Fatalf("entries for skill %d = %d (list length %d), want 1", skill, n, len(list))
		}
	})
}
