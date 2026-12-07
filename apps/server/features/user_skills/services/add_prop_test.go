package services_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

const (
	addUserX = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	addUserY = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

var addLevels = []string{"basic", "intermediate", "advanced"}

type addVerifier struct{}

func (addVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// addCtx returns a context carrying userID, built through the real
// Authenticate middleware.
func addCtx(t interface {
	Helper()
	Fatal(args ...any)
}, userID string) context.Context {
	t.Helper()
	var got context.Context
	h := middleware.Authenticate(addVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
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

func addNewService() (*services.Service, *fakerepo.Repo) {
	repo := fakerepo.New()
	for id := int64(1); id <= 5; id++ {
		repo.RegisterSkill(id, "skill")
	}
	return services.New(repo), repo
}

func addValidLevel() *rapid.Generator[string] { return rapid.SampledFrom(addLevels) }

// addInvalidLevel generates any string that is not a valid level (the empty string means the default on add, so it is excluded).
func addInvalidLevel() *rapid.Generator[string] {
	return rapid.String().Filter(func(s string) bool {
		if s == "" {
			return false
		}
		for _, l := range addLevels {
			if s == l {
				return false
			}
		}
		return true
	})
}

func addCount(t *rapid.T, svc *services.Service, ctx context.Context) int {
	t.Helper()
	list, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return len(list)
}

// Feature: user-auth-and-skills, Property 20: Add-skill validation
//
// **Validates: Requirements 17.3, 17.4, 17.5**
func TestPropAddSkillValidation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		svc, _ := addNewService()
		ctx := addCtx(t, addUserX)

		rejected := func(in services.AddInput) {
			t.Helper()
			if _, err := svc.Add(ctx, in); !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("Add(%+v) error = %v, want ErrInvalidInput", in, err)
			}
			if n := addCount(t, svc, ctx); n != 0 {
				t.Fatalf("rejected add created %d rows", n)
			}
		}

		level := addValidLevel().Draw(t, "level")

		// skill_id <= 0
		rejected(services.AddInput{
			SkillID:    rapid.Int64Range(math.MinInt64, 0).Draw(t, "badSkill"),
			SkillLevel: level,
		})
		// invalid level
		rejected(services.AddInput{
			SkillID:    rapid.Int64Range(1, 5).Draw(t, "skill"),
			SkillLevel: addInvalidLevel().Draw(t, "badLevel"),
		})

		// valid input succeeds
		skill := rapid.Int64Range(1, 5).Draw(t, "okSkill")
		got, err := svc.Add(ctx, services.AddInput{SkillID: skill, SkillLevel: level})
		if err != nil {
			t.Fatalf("valid Add: %v", err)
		}
		if got.Skill.ID != skill || got.SkillLevel != level || got.Locked {
			t.Fatalf("Add returned %+v", got)
		}
		if n := addCount(t, svc, ctx); n != 1 {
			t.Fatalf("rows = %d, want 1", n)
		}
	})
}

// Side check: a valid but unknown skill yields ErrSkillNotFound and no row.
func TestPropAddUnknownSkill(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		svc, _ := addNewService()
		ctx := addCtx(t, addUserX)
		_, err := svc.Add(ctx, services.AddInput{
			SkillID:    rapid.Int64Range(6, math.MaxInt64).Draw(t, "skill"),
			SkillLevel: addValidLevel().Draw(t, "level"),
		})
		if !errors.Is(err, services.ErrSkillNotFound) {
			t.Fatalf("error = %v, want ErrSkillNotFound", err)
		}
		if n := addCount(t, svc, ctx); n != 0 {
			t.Fatalf("rows = %d, want 0", n)
		}
	})
}

// Feature: user-auth-and-skills, Property 21: A user cannot hold a skill twice
//
// **Validates: Requirements 17.7**
func TestPropAddSkillTwice(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		svc, _ := addNewService()
		ctxX := addCtx(t, addUserX)
		ctxY := addCtx(t, addUserY)

		skill := rapid.Int64Range(1, 5).Draw(t, "skill")
		first, err := svc.Add(ctxX, services.AddInput{
			SkillID:    skill,
			SkillLevel: addValidLevel().Draw(t, "level1"),
		})
		if err != nil {
			t.Fatalf("first Add: %v", err)
		}

		_, err = svc.Add(ctxX, services.AddInput{
			SkillID:    skill,
			SkillLevel: addValidLevel().Draw(t, "level2"),
		})
		if !errors.Is(err, services.ErrDuplicate) {
			t.Fatalf("second Add error = %v, want ErrDuplicate", err)
		}

		list, err := svc.List(ctxX)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("rows = %d, want 1", len(list))
		}
		after := list[0]
		if after.ID != first.ID || after.SkillLevel != first.SkillLevel ||
			after.Skill != first.Skill || !after.UpdatedAt.Equal(first.UpdatedAt) {
			t.Fatalf("existing row changed: before %+v, after %+v", first, after)
		}

		// A different user can add the same skill.
		if _, err := svc.Add(ctxY, services.AddInput{SkillID: skill, SkillLevel: "basic"}); err != nil {
			t.Fatalf("other user Add: %v", err)
		}
	})
}
