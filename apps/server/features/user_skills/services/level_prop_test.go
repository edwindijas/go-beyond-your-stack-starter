package services_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

const lvlUser = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"

type lvlVerifier struct{}

func (lvlVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// lvlCtx returns a context carrying lvlUser, built through the real
// Authenticate middleware.
func lvlCtx(t *rapid.T) context.Context {
	var got context.Context
	h := middleware.Authenticate(lvlVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+lvlUser)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("authenticate did not call next")
	}
	return got
}

func lvlIsValid(s string) bool {
	return s == "basic" || s == "intermediate" || s == "advanced"
}

// lvlString mixes arbitrary strings with valid levels, near misses and the
// empty string so both sides of the rule are exercised often.
func lvlString() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.String(),
		rapid.SampledFrom([]string{
			"", "basic", "intermediate", "advanced",
			"Basic", "ADVANCED", " basic", "basic ", "expert", "beginner", "basic\n",
		}),
	)
}

// Feature: profile-and-skills-management, Property 3: Skill level validation
//
// **Validates: Requirements 5.2, 5.7, 6.3**
func TestPropSkillLevelValidation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		repo.RegisterSkill(1, "one")
		repo.RegisterSkill(2, "two")
		svc := services.New(repo)
		ctx := lvlCtx(t)

		list := func() []repositories.UserSkill {
			rows, err := svc.List(ctx)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			return rows
		}

		// Add: empty means basic; otherwise the level must be valid.
		addLevel := lvlString().Draw(t, "addLevel")
		before := list()
		got, err := svc.Add(ctx, services.AddInput{SkillID: 1, SkillLevel: addLevel})
		if addLevel == "" || lvlIsValid(addLevel) {
			if err != nil {
				t.Fatalf("Add(%q): %v", addLevel, err)
			}
			want := addLevel
			if want == "" {
				want = "basic"
			}
			if got.SkillLevel != want {
				t.Fatalf("Add(%q) level = %q, want %q", addLevel, got.SkillLevel, want)
			}
		} else {
			if !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("Add(%q) error = %v, want ErrInvalidInput", addLevel, err)
			}
			if after := list(); !reflect.DeepEqual(before, after) {
				t.Fatalf("rejected Add changed stored skills: %+v -> %+v", before, after)
			}
			// Create a valid row so UpdateLevel has a target.
			got, err = svc.Add(ctx, services.AddInput{SkillID: 1})
			if err != nil {
				t.Fatalf("Add default: %v", err)
			}
		}

		// UpdateLevel: no empty default; the level must be valid.
		upLevel := lvlString().Draw(t, "updateLevel")
		before = list()
		updated, err := svc.UpdateLevel(ctx, got.ID, upLevel)
		if lvlIsValid(upLevel) {
			if err != nil {
				t.Fatalf("UpdateLevel(%q): %v", upLevel, err)
			}
			if updated.SkillLevel != upLevel {
				t.Fatalf("UpdateLevel(%q) level = %q", upLevel, updated.SkillLevel)
			}
			return
		}
		if !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("UpdateLevel(%q) error = %v, want ErrInvalidInput", upLevel, err)
		}
		if after := list(); !reflect.DeepEqual(before, after) {
			t.Fatalf("rejected UpdateLevel changed stored skills: %+v -> %+v", before, after)
		}
	})
}
