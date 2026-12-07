package services_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

var (
	isoUsers  = []string{userA, userB, "33333333-3333-4333-8333-333333333333"}
	isoLevels = []string{"basic", "intermediate", "advanced"}
)

// Feature: profile-and-skills-management, Property 7: Ownership isolation
//
// For any two distinct users A and B and any user-skill id owned by B
// (locked or not), Get, UpdateLevel and Remove by A fail with ErrNotFound,
// never ErrLocked, and the skills of both users are unchanged.
//
// **Validates: Requirements 2.7, 6.6, 7.3**
func TestProp_OwnershipIsolationLockedAndCrossWrites(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		const skillCount = 6
		repo := fakerepo.New()
		for i := int64(1); i <= skillCount; i++ {
			repo.RegisterSkill(i, "skill"+string(rune('A'+i)))
		}
		svc := services.New(repo)

		ia := rapid.IntRange(0, len(isoUsers)-1).Draw(rt, "userA")
		ib := rapid.IntRange(0, len(isoUsers)-2).Draw(rt, "userB")
		if ib >= ia {
			ib++ // guarantees two distinct users
		}
		a, b := isoUsers[ia], isoUsers[ib]
		ctxA := ctxFor(t, a)
		ctxB := ctxFor(t, b)

		// Give each user a random set of skills, some of them locked.
		isoSeed := func(user string, label string) []repositories.UserSkill {
			skills := rapid.SliceOfNDistinct(rapid.Int64Range(1, skillCount), 0, skillCount, func(v int64) int64 { return v }).Draw(rt, label+"Skills")
			var rows []repositories.UserSkill
			for _, sid := range skills {
				level := rapid.SampledFrom(isoLevels).Draw(rt, label+"Level")
				var row repositories.UserSkill
				var err error
				if rapid.Bool().Draw(rt, label+"Locked") {
					row, err = repo.SeedLocked(user, sid, level)
				} else {
					row, err = repo.Create(context.Background(), user, repositories.NewUserSkill{SkillID: sid, SkillLevel: level})
				}
				if err != nil {
					rt.Fatalf("seed %s: %v", label, err)
				}
				rows = append(rows, row)
			}
			return rows
		}
		bRows := isoSeed(b, "b")
		isoSeed(a, "a")
		if len(bRows) == 0 {
			rt.Skip("user B holds no skills")
		}

		isoList := func(ctx context.Context) []repositories.UserSkill {
			rows, err := svc.List(ctx)
			if err != nil {
				rt.Fatalf("List: %v", err)
			}
			return rows
		}
		beforeA, beforeB := isoList(ctxA), isoList(ctxB)

		steps := rapid.IntRange(1, 20).Draw(rt, "steps")
		for i := 0; i < steps; i++ {
			target := rapid.SampledFrom(bRows).Draw(rt, "target")
			var err error
			switch op := rapid.SampledFrom([]string{"get", "update", "remove"}).Draw(rt, "op"); op {
			case "get":
				_, err = svc.Get(ctxA, target.ID)
			case "update":
				_, err = svc.UpdateLevel(ctxA, target.ID, rapid.SampledFrom(isoLevels).Draw(rt, "newLevel"))
			default:
				err = svc.Remove(ctxA, target.ID)
			}
			if !errors.Is(err, services.ErrNotFound) {
				rt.Fatalf("A on B's row (locked=%v): got %v, want ErrNotFound", target.Locked, err)
			}
			if errors.Is(err, services.ErrLocked) {
				rt.Fatalf("A on B's row leaked ErrLocked")
			}
		}

		if after := isoList(ctxA); !reflect.DeepEqual(beforeA, after) {
			rt.Fatalf("A's skills changed:\nbefore %+v\nafter  %+v", beforeA, after)
		}
		if after := isoList(ctxB); !reflect.DeepEqual(beforeB, after) {
			rt.Fatalf("B's skills changed:\nbefore %+v\nafter  %+v", beforeB, after)
		}
	})
}
