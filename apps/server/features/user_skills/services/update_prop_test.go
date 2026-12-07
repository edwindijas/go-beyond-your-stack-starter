package services_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

var updLevels = []string{"beginner", "intermediate", "advanced", "expert"}

func updValidLevel() *rapid.Generator[string] {
	return rapid.SampledFrom(updLevels)
}

func updOptYears() *rapid.Generator[*float64] {
	return rapid.OneOf(
		rapid.Just[*float64](nil),
		rapid.Map(rapid.Float64Range(0, 80), func(v float64) *float64 { return &v }),
	)
}

func updInvalidLevel() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		s := rapid.String().Draw(t, "level")
		for _, l := range updLevels {
			if s == l {
				return s + "!"
			}
		}
		return s
	})
}

func updInvalidYears() *rapid.Generator[float64] {
	return rapid.OneOf(
		rapid.Float64Range(-1e6, -1e-9),
		rapid.Float64Range(math.Nextafter(80, 100), 1e6),
		rapid.SampledFrom([]float64{math.NaN(), math.Inf(1), math.Inf(-1)}),
	)
}

// Feature: user-auth-and-skills, Property 22: Update replaces mutable fields
//
// **Validates: Requirements 18.1, 18.3**
func TestPropUpdateReplacesMutableFields(t *testing.T) {
	ctx := ctxFor(t, userA)
	rapid.Check(t, func(rt *rapid.T) {
		svc, _ := newService()
		created, err := svc.Add(ctx, services.AddInput{
			SkillID:           rapid.SampledFrom([]int64{1, 2}).Draw(rt, "skill"),
			ProficiencyLevel:  updValidLevel().Draw(rt, "level0"),
			YearsOfExperience: updOptYears().Draw(rt, "years0"),
		})
		if err != nil {
			rt.Fatalf("add: %v", err)
		}
		level := updValidLevel().Draw(rt, "level")
		years := updOptYears().Draw(rt, "years")

		got, err := svc.Update(ctx, created.ID, services.UpdateInput{ProficiencyLevel: level, YearsOfExperience: years})
		if err != nil {
			rt.Fatalf("update: %v", err)
		}
		if got.ProficiencyLevel != level {
			rt.Fatalf("level = %q, want %q", got.ProficiencyLevel, level)
		}
		if (years == nil) != (got.YearsOfExperience == nil) ||
			(years != nil && *years != *got.YearsOfExperience) {
			rt.Fatalf("years = %v, want %v", got.YearsOfExperience, years)
		}
		if got.ID != created.ID || got.UserID != created.UserID || got.Skill != created.Skill {
			rt.Fatalf("identity changed: %+v -> %+v", created, got)
		}
		if got.UpdatedAt.Before(created.UpdatedAt) {
			rt.Fatalf("updated_at decreased: %v -> %v", created.UpdatedAt, got.UpdatedAt)
		}
		stored, err := svc.Get(ctx, created.ID)
		if err != nil {
			rt.Fatalf("get: %v", err)
		}
		if !reflect.DeepEqual(stored, got) {
			rt.Fatalf("stored %+v differs from returned %+v", stored, got)
		}
	})
}

// Feature: user-auth-and-skills, Property 23: Invalid updates change nothing
//
// **Validates: Requirements 18.5**
func TestPropInvalidUpdatesChangeNothing(t *testing.T) {
	ctx := ctxFor(t, userA)
	rapid.Check(t, func(rt *rapid.T) {
		svc, _ := newService()
		created, err := svc.Add(ctx, services.AddInput{
			SkillID:           1,
			ProficiencyLevel:  updValidLevel().Draw(rt, "level0"),
			YearsOfExperience: updOptYears().Draw(rt, "years0"),
		})
		if err != nil {
			rt.Fatalf("add: %v", err)
		}

		var in services.UpdateInput
		if rapid.Bool().Draw(rt, "badLevel") {
			in = services.UpdateInput{
				ProficiencyLevel:  updInvalidLevel().Draw(rt, "level"),
				YearsOfExperience: updOptYears().Draw(rt, "years"),
			}
		} else {
			y := updInvalidYears().Draw(rt, "badYears")
			in = services.UpdateInput{ProficiencyLevel: updValidLevel().Draw(rt, "level"), YearsOfExperience: &y}
		}

		if _, err := svc.Update(ctx, created.ID, in); !errors.Is(err, services.ErrInvalidInput) {
			rt.Fatalf("update(%+v) err = %v, want ErrInvalidInput", in, err)
		}
		stored, err := svc.Get(ctx, created.ID)
		if err != nil {
			rt.Fatalf("get: %v", err)
		}
		var want repositories.UserSkill = created
		if !reflect.DeepEqual(stored, want) {
			rt.Fatalf("row changed: %+v -> %+v", want, stored)
		}
	})
}
