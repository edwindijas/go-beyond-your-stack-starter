package services_test

import (
	"errors"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

var updLevels = []string{"basic", "intermediate", "advanced"}

func updValidLevel() *rapid.Generator[string] {
	return rapid.SampledFrom(updLevels)
}

func updInvalidLevel() *rapid.Generator[string] {
	return rapid.String().Filter(func(s string) bool {
		for _, l := range updLevels {
			if s == l {
				return false
			}
		}
		return true
	})
}

// UpdateLevel replaces the level and keeps everything else.
func TestPropUpdateLevelReplacesLevel(t *testing.T) {
	ctx := ctxFor(t, userA)
	rapid.Check(t, func(rt *rapid.T) {
		svc, _ := newService()
		created, err := svc.Add(ctx, services.AddInput{
			SkillID:    rapid.SampledFrom([]int64{1, 2}).Draw(rt, "skill"),
			SkillLevel: updValidLevel().Draw(rt, "level0"),
		})
		if err != nil {
			rt.Fatalf("add: %v", err)
		}
		level := updValidLevel().Draw(rt, "level")

		got, err := svc.UpdateLevel(ctx, created.ID, level)
		if err != nil {
			rt.Fatalf("update: %v", err)
		}
		if got.SkillLevel != level {
			rt.Fatalf("level = %q, want %q", got.SkillLevel, level)
		}
		if got.ID != created.ID || got.UserID != created.UserID || got.Skill != created.Skill || got.Locked {
			rt.Fatalf("identity changed: %+v -> %+v", created, got)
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

// An invalid level, including the empty string, changes nothing.
func TestPropInvalidLevelUpdateChangesNothing(t *testing.T) {
	ctx := ctxFor(t, userA)
	rapid.Check(t, func(rt *rapid.T) {
		svc, _ := newService()
		created, err := svc.Add(ctx, services.AddInput{SkillID: 1, SkillLevel: updValidLevel().Draw(rt, "level0")})
		if err != nil {
			rt.Fatalf("add: %v", err)
		}
		bad := updInvalidLevel().Draw(rt, "bad")
		if _, err := svc.UpdateLevel(ctx, created.ID, bad); !errors.Is(err, services.ErrInvalidInput) {
			rt.Fatalf("update(%q) err = %v, want ErrInvalidInput", bad, err)
		}
		stored, err := svc.Get(ctx, created.ID)
		if err != nil {
			rt.Fatalf("get: %v", err)
		}
		if !reflect.DeepEqual(stored, created) {
			rt.Fatalf("row changed: %+v -> %+v", created, stored)
		}
	})
}
